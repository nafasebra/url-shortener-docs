package urls

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"url-shortener/internal/httpapi"
)

const requestTimeout = 5 * time.Second

// Handler exposes the URL shortening HTTP endpoints.
type Handler struct {
	service *Service
}

// NewHandler creates a URL handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes mounts the routes without authentication middleware. Handlers
// still require the authenticated user ID on the request context.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	h.RegisterRoutesWithAuth(mux, nil)
}

// RegisterRoutesWithAuth mounts protected routes behind authMiddleware and
// leaves the public redirect route unprotected.
func (h *Handler) RegisterRoutesWithAuth(mux *http.ServeMux, authMiddleware func(http.Handler) http.Handler) {
	if authMiddleware == nil {
		authMiddleware = func(next http.Handler) http.Handler { return next }
	}

	mux.Handle("POST /urls", authMiddleware(http.HandlerFunc(h.create)))
	mux.Handle("GET /urls", authMiddleware(http.HandlerFunc(h.list)))
	mux.Handle("DELETE /urls/{url_id}", authMiddleware(http.HandlerFunc(h.delete)))
	mux.HandleFunc("GET /{short_code}", h.redirect)
}

// create handles POST /urls for an authenticated user.
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(r.Context())
	if !ok {
		httpapi.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	var req CreateRequest
	if err := decoder.Decode(&req); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "Invalid URL.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	created, err := h.service.CreateURL(ctx, userID, req.URL)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidURL):
			httpapi.WriteError(w, http.StatusBadRequest, "Invalid URL.")
		case errors.Is(err, ErrRateLimited):
			httpapi.WriteError(w, http.StatusTooManyRequests, "Rate limit exceeded. Try again later.")
		default:
			httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		}
		return
	}

	httpapi.WriteJSON(w, http.StatusCreated, CreateResponse{
		Code:    http.StatusCreated,
		Message: "URL created or retrieved successfully.",
		Data:    h.service.ToResponse(created),
	})
}

// list handles GET /urls with cursor-based pagination.
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(r.Context())
	if !ok {
		httpapi.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	limit := 0
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 {
			httpapi.WriteError(w, http.StatusBadRequest, "Invalid pagination parameters.")
			return
		}
		limit = parsed
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	found, nextCursor, err := h.service.ListURLs(ctx, userID, limit, r.URL.Query().Get("cursor"))
	if err != nil {
		if errors.Is(err, errInvalidCursor) {
			httpapi.WriteError(w, http.StatusBadRequest, "Invalid pagination parameters.")
			return
		}
		httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		return
	}

	data := make([]Response, 0, len(found))
	for _, item := range found {
		data = append(data, h.service.ToResponse(item))
	}

	pagination := Pagination{
		Limit:   limit,
		HasMore: nextCursor != "",
	}
	if pagination.Limit == 0 {
		pagination.Limit = defaultListLimit
	}
	if nextCursor != "" {
		pagination.NextCursor = &nextCursor
	}

	httpapi.WriteJSON(w, http.StatusOK, ListResponse{
		Code:       http.StatusOK,
		Message:    "URLs retrieved successfully.",
		Data:       data,
		Pagination: pagination,
	})
}

// delete handles DELETE /urls/{url_id} by soft-deleting the association.
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := httpapi.UserID(r.Context())
	if !ok {
		httpapi.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	urlID, err := strconv.ParseInt(r.PathValue("url_id"), 10, 64)
	if err != nil || urlID <= 0 {
		httpapi.WriteError(w, http.StatusNotFound, "URL not found.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	if err := h.service.DeleteURL(ctx, userID, urlID); err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotOwner) {
			httpapi.WriteError(w, http.StatusNotFound, "URL not found.")
			return
		}
		httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// redirect handles the public GET /{short_code} route.
func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	originalURL, err := h.service.ResolveURL(ctx, shortCode)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httpapi.WriteError(w, http.StatusNotFound, "Short URL not found.")
			return
		}
		httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		return
	}

	http.Redirect(w, r, originalURL, http.StatusMovedPermanently)
}

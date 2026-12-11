package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"url-shortener/internal/httpapi"
	"url-shortener/internal/session"
)

const (
	defaultSessionTTL   = 24 * time.Hour
	defaultCookieSecure = true
)

// Handler exposes the authentication HTTP endpoints.
type Handler struct {
	service      *Service
	sessionTTL   time.Duration
	cookieSecure bool
}

// NewHandler creates an auth handler with production defaults.
func NewHandler(service *Service) *Handler {
	return NewHandlerWithConfig(service, defaultSessionTTL, defaultCookieSecure)
}

// NewHandlerWithConfig creates an auth handler with explicit session settings.
func NewHandlerWithConfig(service *Service, sessionTTL time.Duration, cookieSecure bool) *Handler {
	return &Handler{
		service:      service,
		sessionTTL:   sessionTTL,
		cookieSecure: cookieSecure,
	}
}

// RegisterRoutes mounts the public auth endpoints on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/register", h.register)
	mux.HandleFunc("POST /auth/login", h.login)
	mux.HandleFunc("POST /auth/logout", h.logout)
}

// register creates a user account from a JSON request body.
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	var req RegisterRequest
	if err := decoder.Decode(&req); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "Invalid email or password.")
		return
	}

	if _, err := h.service.Register(r.Context(), req.Email, req.Password); err != nil {
		switch {
		case errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrInvalidPassword):
			httpapi.WriteError(w, http.StatusBadRequest, "Invalid email or password.")
		case errors.Is(err, ErrEmailTaken):
			httpapi.WriteError(w, http.StatusConflict, "Email is already registered.")
		case errors.Is(err, ErrRateLimited):
			httpapi.WriteError(w, http.StatusTooManyRequests, "Too many registration attempts. Try again later.")
		default:
			httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		}
		return
	}

	httpapi.WriteJSON(w, http.StatusCreated, map[string]any{
		"code":    http.StatusCreated,
		"message": "User registered successfully.",
	})
}

// login validates credentials and sets a session cookie on success.
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	var req LoginRequest
	if err := decoder.Decode(&req); err != nil {
		httpapi.WriteError(w, http.StatusBadRequest, "Invalid email or password.")
		return
	}

	sessionID, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			httpapi.WriteError(w, http.StatusUnauthorized, "Invalid email or password.")
		case errors.Is(err, ErrRateLimited):
			httpapi.WriteError(w, http.StatusTooManyRequests, "Too many login attempts. Try again later.")
		default:
			httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		}
		return
	}

	session.SetCookie(w, sessionID, h.sessionTTL, h.cookieSecure)
	httpapi.WriteJSON(w, http.StatusOK, map[string]any{
		"code":    http.StatusOK,
		"message": "Login successful.",
	})
}

// logout revokes the session in Redis and clears the browser cookie.
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(session.CookieName)
	if err != nil {
		httpapi.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}

	if err := h.service.Logout(r.Context(), cookie.Value); err != nil {
		if errors.Is(err, ErrUnauthenticated) {
			httpapi.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		} else {
			httpapi.WriteError(w, http.StatusInternalServerError, "Internal server error.")
		}
		return
	}

	session.ClearCookie(w, h.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

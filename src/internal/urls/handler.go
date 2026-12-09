package urls

import "net/http"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /urls", h.create)
	mux.HandleFunc("GET /urls", h.list)
	mux.HandleFunc("DELETE /urls/{url_id}", h.delete)
	mux.HandleFunc("GET /{short_code}", h.redirect)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	// TODO: require authentication, apply the per-user 15-second creation limit,
	// validate and normalize the URL, deduplicate globally, and return 201.
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	// TODO: require authentication and return only the current user's active URLs
	// using cursor-based pagination (limit + cursor).
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	// TODO: require authentication, verify ownership, soft-delete the user_urls
	// association by setting deleted_at, and return 204.
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	// TODO: look up the short code globally and return 301 to original_url.
	// This endpoint is public and returns 404 when the code does not exist.
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

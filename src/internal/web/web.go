// Package web renders the server-side HTML pages and connects the browser
// forms to the auth and URL services. It keeps HTML concerns separate from the
// JSON API handlers.
package web

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"url-shortener/internal/auth"
	"url-shortener/internal/session"
	"url-shortener/internal/urls"
)

const requestTimeout = 5 * time.Second

// pageFiles are the full HTML documents rendered by this package. The leftover
// wiki fragments (view.html, edit.html) are intentionally excluded.
var pageFiles = []string{
	"index.html",
	"login.html",
	"register.html",
	"dashboard.html",
	"error.html",
}

// Handler serves the server-rendered web UI.
type Handler struct {
	templates    *template.Template
	logger       *slog.Logger
	auth         *auth.Service
	urls         *urls.Service
	sessions     *session.Manager
	sessionTTL   time.Duration
	cookieSecure bool
}

// New parses the templates in templatesDir and returns a web handler.
func New(
	templatesDir string,
	authService *auth.Service,
	urlService *urls.Service,
	sessions *session.Manager,
	sessionTTL time.Duration,
	cookieSecure bool,
	logger *slog.Logger,
) (*Handler, error) {
	files := make([]string, 0, len(pageFiles))
	for _, name := range pageFiles {
		files = append(files, filepath.Join(templatesDir, name))
	}

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		return nil, err
	}

	return &Handler{
		templates:    tmpl,
		logger:       logger,
		auth:         authService,
		urls:         urlService,
		sessions:     sessions,
		sessionTTL:   sessionTTL,
		cookieSecure: cookieSecure,
	}, nil
}

// RegisterRoutes mounts the HTML pages and browser form endpoints on mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.index)
	mux.HandleFunc("GET /login", h.loginPage)
	mux.HandleFunc("GET /register", h.registerPage)
	mux.HandleFunc("GET /dashboard", h.dashboard)

	mux.HandleFunc("POST /web/login", h.login)
	mux.HandleFunc("POST /web/register", h.register)
	mux.HandleFunc("POST /web/logout", h.logout)
	mux.HandleFunc("POST /web/urls", h.createURL)
}

// loginPage renders the login form, sending authenticated users to the
// dashboard.
type loginPage struct {
	Email   string
	Error   string
	Success string
}

// registerPage is the view model for the registration form.
type registerPage struct {
	Email string
	Error string
}

// urlView is one row in the dashboard link list.
type urlView struct {
	ID          string
	ShortURL    string
	OriginalURL string
	CreatedAt   string
}

// dashboardPage is the view model for the dashboard.
type dashboardPage struct {
	Email       string
	Error       string
	Success     string
	OriginalURL string
	URLs        []urlView
	PrevCursor  string
	NextCursor  string
}

// errorPage is the view model for the shared error page.
type errorPage struct {
	Status  int
	Title   string
	Message string
}

// index renders the public landing page.
func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, "index.html", nil)
}

// loginPage renders the login form or redirects an existing session.
func (h *Handler) loginPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.currentUserID(r); ok {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	page := loginPage{}
	if r.URL.Query().Get("registered") != "" {
		page.Success = "Account created. Please log in."
	}
	h.render(w, http.StatusOK, "login.html", page)
}

// registerPage renders the registration form or redirects an existing session.
func (h *Handler) registerPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.currentUserID(r); ok {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	h.render(w, http.StatusOK, "register.html", registerPage{})
}

// login validates credentials, stores the session cookie, and redirects to the
// dashboard.
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	email := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	sessionID, err := h.auth.Login(ctx, email, password)
	if err != nil {
		message := "Invalid email or password."
		if errors.Is(err, auth.ErrRateLimited) {
			message = "Too many login attempts. Try again later."
		}
		h.render(w, http.StatusUnauthorized, "login.html", loginPage{
			Email: email,
			Error: message,
		})
		return
	}

	session.SetCookie(w, sessionID, h.sessionTTL, h.cookieSecure)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// register creates an account from the registration form and redirects to the
// login page.
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	email := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")

	page := registerPage{Email: email}
	if password != r.PostFormValue("confirm_password") {
		page.Error = "Passwords do not match."
		h.render(w, http.StatusBadRequest, "register.html", page)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	if _, err := h.auth.Register(ctx, email, password); err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidEmail), errors.Is(err, auth.ErrInvalidPassword):
			page.Error = "Use a valid email and a password of at least 8 characters."
			h.render(w, http.StatusBadRequest, "register.html", page)
		case errors.Is(err, auth.ErrEmailTaken):
			page.Error = "That email is already registered."
			h.render(w, http.StatusConflict, "register.html", page)
		case errors.Is(err, auth.ErrRateLimited):
			page.Error = "Too many registration attempts. Try again later."
			h.render(w, http.StatusTooManyRequests, "register.html", page)
		default:
			h.renderError(w, http.StatusInternalServerError, "Something went wrong.",
				"We could not create your account. Please try again.")
		}
		return
	}

	http.Redirect(w, r, "/login?registered=1", http.StatusSeeOther)
}

// logout revokes the session and clears the cookie.
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(session.CookieName); err == nil {
		_ = h.auth.Logout(r.Context(), cookie.Value)
	}
	session.ClearCookie(w, h.cookieSecure)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// dashboard renders the authenticated user's links.
func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.currentUserID(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	success := ""
	if r.URL.Query().Get("created") != "" {
		success = "Short link created."
	}
	h.renderDashboard(w, r, userID, "", "", success)
}

// createURL creates a short URL from the dashboard form.
func (h *Handler) createURL(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.currentUserID(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()
	originalURL := strings.TrimSpace(r.PostFormValue("original_url"))

	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	if _, err := h.urls.CreateURL(ctx, userID, originalURL); err != nil {
		switch {
		case errors.Is(err, urls.ErrInvalidURL):
			h.renderDashboard(w, r, userID, originalURL,
				"Enter a valid http or https URL.", "")
		case errors.Is(err, urls.ErrRateLimited):
			h.renderDashboard(w, r, userID, originalURL,
				"You can create one link every 15 seconds.", "")
		default:
			h.renderError(w, http.StatusInternalServerError, "Something went wrong.",
				"We could not create your link. Please try again.")
		}
		return
	}

	http.Redirect(w, r, "/dashboard?created=1", http.StatusSeeOther)
}

// renderDashboard loads the user's account and links and renders the page.
func (h *Handler) renderDashboard(w http.ResponseWriter, r *http.Request, userID int64, originalURL, errMessage, success string) {
	ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
	defer cancel()

	user, err := h.auth.UserByID(ctx, userID)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	found, nextCursor, err := h.urls.ListURLs(ctx, userID, 0, r.URL.Query().Get("cursor"))
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Something went wrong.",
			"We could not load your links. Please try again.")
		return
	}

	views := make([]urlView, 0, len(found))
	for _, item := range found {
		views = append(views, urlView{
			ID:          strconv.FormatInt(item.ID, 10),
			ShortURL:    h.urls.ShortURL(item.ShortCode),
			OriginalURL: item.OriginalURL,
			CreatedAt:   item.CreatedAt.UTC().Format("2006-01-02 15:04"),
		})
	}

	h.render(w, http.StatusOK, "dashboard.html", dashboardPage{
		Email:       user.Email,
		Error:       errMessage,
		Success:     success,
		OriginalURL: originalURL,
		URLs:        views,
		NextCursor:  nextCursor,
	})
}

// currentUserID resolves the session cookie to a user ID.
func (h *Handler) currentUserID(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie(session.CookieName)
	if err != nil {
		return 0, false
	}
	userID, err := h.sessions.Get(r.Context(), cookie.Value)
	if err != nil {
		return 0, false
	}
	return userID, true
}

// renderError writes the shared error page.
func (h *Handler) renderError(w http.ResponseWriter, status int, title, message string) {
	h.render(w, status, "error.html", errorPage{
		Status:  status,
		Title:   title,
		Message: message,
	})
}

// render executes a template into a buffer before writing so a template error
// never leaves a partial response.
func (h *Handler) render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	if err := h.templates.ExecuteTemplate(&buf, name, data); err != nil {
		h.logger.Error("render template", "template", name, "error", err)
		http.Error(w, "Internal server error.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

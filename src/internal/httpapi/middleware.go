package httpapi

import (
	"context"
	"net/http"

	"url-shortener/internal/session"
)

type contextKey string

const userIDKey contextKey = "user_id"

// RequireAuth resolves the session cookie to a user ID and stores it on the
// request context. Requests without a valid session receive 401.
func RequireAuth(sessions *session.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(session.CookieName)
			if err != nil {
				WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}

			userID, err := sessions.Get(r.Context(), cookie.Value)
			if err != nil {
				WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserID returns the authenticated user ID injected by RequireAuth.
func UserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}

package middleware

import (
	"context"
	"net/http"
	"strings"

	"taskflow/backend/internal/auth"
	"taskflow/backend/internal/http/response"

	"github.com/google/uuid"
)

type contextKey string

const userContextKey contextKey = "auth_user"

type User struct {
	ID    uuid.UUID
	Email string
}

func RequireAuth(jwtManager *auth.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawAuthHeader := r.Header.Get("Authorization")
			if rawAuthHeader == "" {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			parts := strings.SplitN(rawAuthHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			claims, err := jwtManager.ParseToken(parts[1])
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, User{ID: userID, Email: claims.Email})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func CurrentUser(r *http.Request) (User, bool) {
	u, ok := r.Context().Value(userContextKey).(User)
	return u, ok
}

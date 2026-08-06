package middleware

import (
	"context"
	"net/http"
	"rakamin/internal/core/utils"
	"strings"
)

// UserIDKey represents the context key type for user ID.
type UserIDKey string

// IsAdminKey represents the context key type for admin status.
type IsAdminKey string

const (
	// CtxUserID is the context key for storing authenticated user ID.
	CtxUserID UserIDKey = "userID"

	// CtxIsAdmin is the context key for storing admin privilege flag.
	CtxIsAdmin IsAdminKey = "isAdmin"
)

// JWTMiddleware validates JWT and injects user identity into request context.
func JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.ErrorResponseJSON(w, http.StatusUnauthorized, "Authorization header required")
			return
		}

		var tokenString string
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			tokenString = parts[1]
		} else {
			tokenString = authHeader
		}

		if tokenString == "" {
			utils.ErrorResponseJSON(w, http.StatusUnauthorized, "Token not found in Authorization header")
			return
		}

		token, err := utils.ValidateToken(tokenString)
		if err != nil {
			utils.ErrorResponseJSON(w, http.StatusUnauthorized, "Invalid or expired token")
			return
		}

		userID, err := utils.GetUserIDFromToken(token)
		if err != nil {
			utils.ErrorResponseJSON(w, http.StatusUnauthorized, "Failed to get user ID from token")
			return
		}

		isAdmin, err := utils.GetIsAdminFromToken(token)
		if err != nil {
			utils.ErrorResponseJSON(w, http.StatusUnauthorized, "Failed to get admin status from token")
			return
		}

		ctx := context.WithValue(r.Context(), CtxUserID, userID)
		ctx = context.WithValue(ctx, CtxIsAdmin, isAdmin)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AdminMiddleware restricts access to admin users only.
func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		isAdmin, ok := r.Context().Value(CtxIsAdmin).(bool)
		if !ok || !isAdmin {
			http.Error(w, "Forbidden: Admin access required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package api

import (
	"context"
	"net/http"
	"strings"

	"sudoq/internal/server/auth"
	"sudoq/internal/server/db"
)

// AuthMiddleware validates JWT tokens for user requests
func AuthMiddleware(store *db.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				respondError(w, http.StatusUnauthorized, "Missing authorization header")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				respondError(w, http.StatusUnauthorized, "Invalid authorization header")
				return
			}

			claims, err := auth.ValidateToken(parts[1])
			if err != nil {
				respondError(w, http.StatusUnauthorized, "Invalid token")
				return
			}

			// Add claims to request context
			ctx := context.WithValue(r.Context(), "claims", claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AgentAuthMiddleware validates agent tokens
func AgentAuthMiddleware(store *db.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				respondError(w, http.StatusUnauthorized, "Missing authorization header")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				respondError(w, http.StatusUnauthorized, "Invalid authorization header")
				return
			}

			token := parts[1]
			vps, err := store.VerifyAgentToken(token)
			if err != nil {
				respondError(w, http.StatusUnauthorized, "Invalid agent token")
				return
			}
			if vps == nil {
				respondError(w, http.StatusUnauthorized, "Agent not found")
				return
			}

			// Add VPS to request context
			ctx := context.WithValue(r.Context(), "vps", vps)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

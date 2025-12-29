package middleware

import (
	"context"
	"net/http"

	"github.com/dnwandana/go-api-template/internal/utils"
)

// ContextKey is the type for context keys
type contextKey string

// UserContextKey is the key used to store user claims in the context
const UserContextKey contextKey = "user"

// RequireAccessToken checks if the request has a valid access token
func RequireAccessToken(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("x-access-token")
		// check if token is provided
		if tokenString == "" {
			utils.WriteError(w, http.StatusUnauthorized, "No token provided")
			return
		}

		// verify token
		claims, err := utils.VerifyToken(tokenString, secret)
		if err != nil {
			if err == utils.ErrExpiredToken {
				utils.WriteError(w, http.StatusUnauthorized, "Token expired")
				return
			}
			utils.WriteError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		// store claims in context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next(w, r.WithContext(ctx))
	}
}

// RequireRefreshToken checks if the request has a valid refresh token
func RequireRefreshToken(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("x-refresh-token")
		// check if token is provided
		if tokenString == "" {
			utils.WriteError(w, http.StatusUnauthorized, "No token provided")
			return
		}

		// verify token
		claims, err := utils.VerifyToken(tokenString, secret)
		if err != nil {
			if err == utils.ErrExpiredToken {
				utils.WriteError(w, http.StatusUnauthorized, "Token expired")
				return
			}
			utils.WriteError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		// store claims in context
		ctx := context.WithValue(r.Context(), UserContextKey, claims)
		next(w, r.WithContext(ctx))
	}
}

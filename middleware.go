package main

import (
	"context"
	"net/http"
	"strings"
)

const CLAIMS_CONTEXT_KEY = "claims"

func authenticatedMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		rawToken := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := parseJWT(rawToken)
		if err != nil {
			EncodeJSON(w, http.StatusUnauthorized, NewAPIError(err))
			return
		}

		ctx := context.WithValue(r.Context(), CLAIMS_CONTEXT_KEY, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

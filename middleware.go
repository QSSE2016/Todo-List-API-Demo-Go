package main

import (
	"context"
	"net/http"
)

const CLAIMS_CONTEXT_KEY = "claims"

func authenticatedMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		claims, err := parseJWT(authHeader)
		if err != nil {
			EncodeJSON(w, http.StatusUnauthorized, err)
			return
		}

		ctx := context.WithValue(r.Context(), CLAIMS_CONTEXT_KEY, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

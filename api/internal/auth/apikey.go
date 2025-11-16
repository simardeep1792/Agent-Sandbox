package auth

import (
	"net/http"
	"os"
	"strings"
)

type APIKeyValidator struct {
	apiKey string
}

func NewAPIKeyValidator() *APIKeyValidator {
	return &APIKeyValidator{
		apiKey: os.Getenv("API_KEY"),
	}
}

func (v *APIKeyValidator) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if v.apiKey == "" {
			next.ServeHTTP(w, r)
			return
		}
		
		auth := r.Header.Get("Authorization")
		if auth == "" {
			http.Error(w, "Missing authorization header", http.StatusUnauthorized)
			return
		}
		
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}
		
		if parts[1] != v.apiKey {
			http.Error(w, "Invalid API key", http.StatusUnauthorized)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}
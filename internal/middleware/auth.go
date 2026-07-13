package middleware

import "net/http"

// APIKeyAuth rejects requests whose X-API-Key header is missing or unknown.
type APIKeyAuth struct {
	keys map[string]struct{}
}

func NewAPIKeyAuth(keys []string) *APIKeyAuth {
	m := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		m[k] = struct{}{}
	}
	return &APIKeyAuth{keys: m}
}

func (a *APIKeyAuth) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := a.keys[r.Header.Get("X-API-Key")]; !ok {
			http.Error(w, "invalid or missing API key", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package middleware

import (
	"context"
	"net/http"
)

type contextKey string

const IdempotencyKeyContextKey contextKey = "idempotency_key"

func Idempotency(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			key := r.Header.Get("Idempotency-Key")
			if key != "" {
				ctx := context.WithValue(r.Context(), IdempotencyKeyContextKey, key)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func GetIdempotencyKey(ctx context.Context) string {
	if key, ok := ctx.Value(IdempotencyKeyContextKey).(string); ok {
		return key
	}
	return ""
}

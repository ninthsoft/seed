package middleware

import (
	"context"
	"net/http"

	"github.com/ninthsoft/seed"
)

// CORS allows requests from any origin without credentialed cross-origin
// access. The wildcard origin is incompatible with Allow-Credentials: true.
func CORS(ctx context.Context, w http.ResponseWriter, req *http.Request, next seed.MiddleWareQueue) bool {
	w.Header().Add("Access-Control-Allow-Origin", "*")
	w.Header().Add("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH, HEAD")
	w.Header().Add("Access-Control-Allow-Headers", "*")

	return next.Next(ctx, w, req)
}

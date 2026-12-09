package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/ninthsoft/seed"
)

func TestCORSWildcardOriginDoesNotAdvertiseCredentials(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("OPTIONS", "/", nil)
	CORS(request.Context(), recorder, request, seed.NewMiddleWareQueue())

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("Access-Control-Allow-Credentials = %q, want absent", got)
	}
}

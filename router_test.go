package seed

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func passthroughMiddleware(_ context.Context, w http.ResponseWriter, req *http.Request, next MiddleWareQueue) bool {
	return next.Next(req.Context(), w, req)
}

func TestRouterRouteMiddlewaresAreIsolated(t *testing.T) {
	router := NewRouter()
	// Three entries leave spare capacity in the underlying slice on common Go
	// runtimes, exercising isolation from append-based aliasing.
	router.Use(passthroughMiddleware)
	router.Use(passthroughMiddleware)
	router.Use(passthroughMiddleware)

	routeMiddleware := func(value string) MiddlewareFunc {
		return func(ctx context.Context, w http.ResponseWriter, req *http.Request, next MiddleWareQueue) bool {
			w.Header().Set("X-Route-Middleware", value)
			return next.Next(ctx, w, req)
		}
	}
	router.HandleFunc(http.MethodGet, "/a", func(context.Context, Request) Response {
		return NopResponse(http.StatusNoContent)
	}, routeMiddleware("a"))
	router.HandleFunc(http.MethodGet, "/b", func(context.Context, Request) Response {
		return NopResponse(http.StatusNoContent)
	}, routeMiddleware("b"))

	for _, path := range []string{"/a", "/b", "/a", "/b"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if got, want := recorder.Header().Get("X-Route-Middleware"), strings.TrimPrefix(path, "/"); got != want {
			t.Errorf("route %s middleware header = %q, want %q", path, got, want)
		}
	}
}

func TestRouterConcurrentRequestsKeepHandlersIsolated(t *testing.T) {
	router := NewRouter()
	router.Use(passthroughMiddleware)
	router.Use(passthroughMiddleware)
	router.Use(passthroughMiddleware)
	router.HandleStd(http.MethodGet, "/a", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "a")
	}))
	router.HandleStd(http.MethodGet, "/b", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "b")
	}))

	const workers = 64
	const requestsPerWorker = 20
	start := make(chan struct{})
	errors := make(chan string, workers*requestsPerWorker)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		path, want := "/a", "a"
		if worker%2 != 0 {
			path, want = "/b", "b"
		}
		wg.Add(1)
		go func(path, want string) {
			defer wg.Done()
			<-start
			for i := 0; i < requestsPerWorker; i++ {
				recorder := httptest.NewRecorder()
				router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
				if got := recorder.Body.String(); got != want {
					errors <- path + " returned " + got + ", want " + want
				}
			}
		}(path, want)
	}
	close(start)
	wg.Wait()
	close(errors)
	for err := range errors {
		t.Error(err)
	}
}

package seed

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestEndpointMapAndFlatMap(t *testing.T) {
	endpoint := NewEndpoint(func(context.Context, Request) (int, error) {
		return 21, nil
	}).Map(func(value int) int {
		return value * 2
	}).FlatMap(func(_ context.Context, _ Request, value int) (string, error) {
		return "answer=" + strconv.Itoa(value), nil
	})

	var got string
	response := endpoint.Handler(func(_ context.Context, value string, err error) Response {
		if err != nil {
			t.Fatalf("unexpected endpoint error: %v", err)
		}
		got = value
		return NopResponse(http.StatusNoContent)
	})(context.Background(), NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)))

	if got != "answer=42" {
		t.Fatalf("endpoint result = %q, want %q", got, "answer=42")
	}
	if _, ok := response.(*nopResponse); !ok {
		t.Fatalf("handler response type = %T, want *nopResponse", response)
	}
}

func TestEndpointPropagatesErrorsAndSkipsTransforms(t *testing.T) {
	wantErr := errors.New("load failed")
	mapCalled := false
	endpoint := NewEndpoint(func(context.Context, Request) (int, error) {
		return 0, wantErr
	}).Map(func(value int) string {
		mapCalled = true
		return "mapped"
	})

	var gotValue string
	var gotErr error
	endpoint.Handler(func(_ context.Context, value string, err error) Response {
		gotValue, gotErr = value, err
		return NopResponse(http.StatusInternalServerError)
	})(context.Background(), NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)))

	if mapCalled {
		t.Fatal("Map function ran after an endpoint error")
	}
	if gotValue != "" {
		t.Fatalf("renderer value = %q, want zero value", gotValue)
	}
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("renderer error = %v, want %v", gotErr, wantErr)
	}
}

func TestEndpointFlatMapError(t *testing.T) {
	wantErr := errors.New("conversion failed")
	endpoint := NewEndpoint(func(context.Context, Request) (int, error) {
		return 1, nil
	}).FlatMap(func(context.Context, Request, int) (string, error) {
		return "", wantErr
	})

	_, gotErr := endpoint.run(context.Background(), NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)))
	if !errors.Is(gotErr, wantErr) {
		t.Fatalf("endpoint error = %v, want %v", gotErr, wantErr)
	}
}

func TestEndpointAdaptsToHTTPHandler(t *testing.T) {
	endpoint := NewEndpoint(func(_ context.Context, req Request) (string, error) {
		return req.HTTPRequest().URL.Path, nil
	})
	router := NewRouter()
	router.HandleFunc(http.MethodGet, "/typed", endpoint.Handler(func(_ context.Context, value string, err error) Response {
		if err != nil {
			t.Fatalf("unexpected endpoint error: %v", err)
		}
		return JsonResponse(http.StatusOK, map[string]string{"path": value})
	}))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/typed", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got, want := recorder.Body.String(), `{"path":"/typed"}`; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestEndpointNilHandlersAndFunctions(t *testing.T) {
	t.Run("nil endpoint handler", func(t *testing.T) {
		endpoint := NewEndpoint[int](nil)
		var gotErr error
		endpoint.Handler(func(_ context.Context, value int, err error) Response {
			if value != 0 {
				t.Fatalf("value = %d, want zero", value)
			}
			gotErr = err
			return NopResponse(http.StatusInternalServerError)
		})(context.Background(), NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)))
		if gotErr == nil {
			t.Fatal("expected nil handler error")
		}
	})

	t.Run("nil renderer", func(t *testing.T) {
		handler := NewEndpoint[int](nil).Handler(nil).Handler()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
		}
	})

	t.Run("nil map function", func(t *testing.T) {
		endpoint := NewEndpoint(func(context.Context, Request) (int, error) {
			return 1, nil
		}).Map[string](nil)
		_, err := endpoint.run(context.Background(), NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)))
		if err == nil {
			t.Fatal("expected nil map function error")
		}
	})

	t.Run("nil flat-map function", func(t *testing.T) {
		endpoint := NewEndpoint(func(context.Context, Request) (int, error) {
			return 1, nil
		}).FlatMap[string](nil)
		_, err := endpoint.run(context.Background(), NewRequest(httptest.NewRequest(http.MethodGet, "/", nil)))
		if err == nil {
			t.Fatal("expected nil flat-map function error")
		}
	})
}

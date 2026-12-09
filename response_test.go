package seed

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJsonResponseWritesStatus(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := JsonResponse(http.StatusAccepted, map[string]string{"ok": "yes"}).WriteTo(recorder); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusAccepted)
	}
}

func TestJSONResponseMarshalErrorWritesInternalServerError(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := JsonResponse(http.StatusOK, make(chan int)).WriteTo(recorder)
	if err == nil {
		t.Fatal("WriteTo() error = nil, want unsupported channel type error")
	}
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestHTMLResponseWritesStatusAndContentType(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := HtmlResponse(http.StatusTeapot, "<h1>tea</h1>").WriteTo(recorder); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if recorder.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusTeapot)
	}
	if got := recorder.Header().Get(HeaderContentType); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := recorder.Body.String(); got != "<h1>tea</h1>" {
		t.Fatalf("body = %q", got)
	}
}

func TestNopResponseStatus(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := NopResponse(http.StatusNoContent).WriteTo(recorder); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

func TestNopResponseZeroStatusDefaultsToOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	if err := NopResponse(0).WriteTo(recorder); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

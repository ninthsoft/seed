package middleware

import (
	"bytes"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFlushSetsImplicitOKStatus(t *testing.T) {
	tests := []struct {
		name   string
		writer interface {
			Flush()
			Status() int
		}
	}{
		{name: "flush", writer: &flushWriter{basicWriter{ResponseWriter: httptest.NewRecorder()}}},
		{name: "flush and hijack", writer: &flushHijackWriter{basicWriter{ResponseWriter: httptest.NewRecorder()}}},
		{name: "HTTP fancy", writer: &httpFancyWriter{basicWriter{ResponseWriter: httptest.NewRecorder()}}},
		{name: "HTTP/2 fancy", writer: &http2FancyWriter{basicWriter{ResponseWriter: httptest.NewRecorder()}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.writer.Flush()
			if got := tt.writer.Status(); got != 200 {
				t.Fatalf("Status() = %d, want 200", got)
			}
		})
	}
}

func TestHttpFancyWriterReadFromWithTeeCountsBytesOnce(t *testing.T) {
	recorder := httptest.NewRecorder()
	var tee bytes.Buffer
	writer := &httpFancyWriter{basicWriter: basicWriter{ResponseWriter: recorder}}
	writer.Tee(&tee)

	n, err := writer.ReadFrom(strings.NewReader("payload"))
	if err != nil {
		t.Fatalf("ReadFrom() error = %v", err)
	}
	if n != int64(len("payload")) {
		t.Fatalf("ReadFrom() count = %d, want %d", n, len("payload"))
	}
	if got := writer.BytesWritten(); got != len("payload") {
		t.Fatalf("BytesWritten() = %d, want %d", got, len("payload"))
	}
	if got := recorder.Body.String(); got != "payload" {
		t.Fatalf("response body = %q", got)
	}
	if got := tee.String(); got != "payload" {
		t.Fatalf("tee body = %q", got)
	}
	if _, ok := interface{}(writer).(io.ReaderFrom); !ok {
		t.Fatal("httpFancyWriter should implement io.ReaderFrom")
	}
}

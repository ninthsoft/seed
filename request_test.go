package seed

import (
	"errors"
	"io"
	"net/http"
	"testing"
)

var errReadBody = errors.New("body read failed")

type failingReadCloser struct {
	data []byte
	done bool
}

func (r *failingReadCloser) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	r.done = true
	return copy(p, r.data), errReadBody
}

func (*failingReadCloser) Close() error { return nil }

func TestRequestJSONUnmarshalReturnsBodyReadError(t *testing.T) {
	req := &http.Request{Body: &failingReadCloser{data: []byte(`{"ok":true}`)}}
	request := NewRequest(req)
	var dst map[string]bool

	err := request.JsonUnmarshal(&dst)
	if !errors.Is(err, errReadBody) {
		t.Fatalf("JsonUnmarshal() error = %v, want body read error", err)
	}
	if err = request.JsonUnmarshal(&dst); !errors.Is(err, errReadBody) {
		t.Fatalf("second JsonUnmarshal() error = %v, want cached body read error", err)
	}
}

func TestRequestJSONUnmarshalHandlesNilRequestAndBody(t *testing.T) {
	tests := []struct {
		name string
		req  *http.Request
	}{
		{name: "nil request"},
		{name: "nil body", req: &http.Request{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dst map[string]bool
			if err := NewRequest(tt.req).JsonUnmarshal(&dst); err == nil {
				t.Fatal("JsonUnmarshal() error = nil, want error")
			}
		})
	}
}

func TestRequestQueryHandlesNilURL(t *testing.T) {
	request := NewRequest(&http.Request{})
	if value, has := request.Query("key"); has || value != "" {
		t.Fatalf("Query() = (%q, %t), want empty and absent", value, has)
	}
}

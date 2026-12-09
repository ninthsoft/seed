package bind

import (
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ninthsoft/seed"
)

type binderInput struct {
	Name string `schema:"name" json:"name"`
	Age  int    `schema:"age" json:"age"`
}

type binderRequiredInput struct {
	Name string `json:"name" validate:"required"`
}

func TestBinderDecodeJSON(t *testing.T) {
	req := httptest.NewRequest("POST", "/?name=query", strings.NewReader(`{"name":"body","age":37}`))
	req.Header.Set("Content-Type", "application/json")
	got, err := NewBinder(seed.NewRequest(req)).Decode[binderInput]()
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Name != "body" || got.Age != 37 {
		t.Fatalf("Decode() = %+v, want body/37", got)
	}
}

func TestBinderDecodeQuery(t *testing.T) {
	req := httptest.NewRequest("GET", "/?name=alice&age=29", nil)
	got, err := NewBinder(seed.NewRequest(req), Query).Decode[binderInput]()
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Name != "alice" || got.Age != 29 {
		t.Fatalf("Decode() = %+v, want alice/29", got)
	}
}

func TestBinderDecodeFormSources(t *testing.T) {
	tests := []struct {
		name     string
		bindType BindType
	}{
		{name: "form", bindType: Form},
		{name: "post form", bindType: PostForm},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{"name": {"bob"}, "age": {"41"}}
			req := httptest.NewRequest("POST", "/", strings.NewReader(values.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			got, err := NewBinder(seed.NewRequest(req), tt.bindType).Decode[binderInput]()
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if got.Name != "bob" || got.Age != 41 {
				t.Fatalf("Decode() = %+v, want bob/41", got)
			}
		})
	}
}

func TestBinderDecodeMultipartForm(t *testing.T) {
	var body strings.Builder
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("name", "carol"); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("age", "32"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/", strings.NewReader(body.String()))
	req.Header.Set("Content-Type", writer.FormDataContentType())

	got, err := NewBinder(seed.NewRequest(req), MultipartForm).Decode[binderInput]()
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Name != "carol" || got.Age != 32 {
		t.Fatalf("Decode() = %+v, want carol/32", got)
	}
}

func TestBinderDecodeErrors(t *testing.T) {
	t.Run("malformed JSON", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":`))
		if _, err := NewBinder(seed.NewRequest(req)).Decode[binderInput](); err == nil {
			t.Fatal("Decode() error = nil, want malformed JSON error")
		}
	})

	t.Run("validation failure", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":""}`))
		if _, err := NewBinder(seed.NewRequest(req)).Decode[binderRequiredInput](); err == nil {
			t.Fatal("Decode() error = nil, want validation error")
		}
	})

	t.Run("nil request", func(t *testing.T) {
		if _, err := NewBinder(nil).Decode[binderInput](); err == nil {
			t.Fatal("Decode() error = nil, want nil request error")
		}
	})

	t.Run("typed nil destination", func(t *testing.T) {
		req := seed.NewRequest(httptest.NewRequest("GET", "/", nil))
		var dst *binderInput
		if err := Should(req, dst, Query); err == nil {
			t.Fatal("Should() error = nil, want nil destination error")
		}
	})

	t.Run("nil request URL", func(t *testing.T) {
		req := seed.NewRequest(&http.Request{})
		if _, err := NewBinder(req, Query).Decode[binderInput](); err == nil {
			t.Fatal("Decode() error = nil, want nil URL error")
		}
	})

	t.Run("invalid bind type", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		if _, err := NewBinder(seed.NewRequest(req), BindType(99)).Decode[binderInput](); err == nil {
			t.Fatal("Decode() error = nil, want invalid bind type error")
		}
	})

	t.Run("non multipart request", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", strings.NewReader("name=dana"))
		if _, err := NewBinder(seed.NewRequest(req), MultipartForm).Decode[binderInput](); err == nil {
			t.Fatal("Decode() error = nil, want multipart form error")
		}
	})
}

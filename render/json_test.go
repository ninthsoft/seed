package render

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ninthsoft/seed"
)

type renderInput struct {
	Name string `json:"name"`
}

type recordingJsonRender struct {
	called bool
	data   interface{}
	err    error
}

func (r *recordingJsonRender) Format(_ context.Context, data interface{}, err error) (int, interface{}) {
	r.called = true
	r.data = data
	r.err = err
	return http.StatusAccepted, map[string]interface{}{"data": data, "failed": err != nil}
}

func TestJSONRendererRender(t *testing.T) {
	formatter := &recordingJsonRender{}
	renderer := JSONRenderer{Formatter: formatter}
	response := renderer.Render(context.Background(), renderInput{Name: "typed"}, nil)
	recorder := httptest.NewRecorder()
	if err := response.WriteTo(recorder); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if !formatter.called {
		t.Fatal("custom formatter was not called")
	}
	if got, ok := formatter.data.(renderInput); !ok || got.Name != "typed" {
		t.Fatalf("formatter data = %#v, want renderInput", formatter.data)
	}
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusAccepted)
	}
	var body struct {
		Data   renderInput `json:"data"`
		Failed bool        `json:"failed"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body.Data.Name != "typed" || body.Failed {
		t.Fatalf("response body = %+v", body)
	}
}

func TestJSONRendererHandlerAdaptsTypedEndpoint(t *testing.T) {
	endpoint := seed.NewEndpoint(func(_ context.Context, _ seed.Request) (renderInput, error) {
		return renderInput{Name: "endpoint"}, nil
	})
	handler := (JSONRenderer{}).Handler(endpoint).Handler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var body jsonTmpl
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body.Code != 0 || body.Msg != "success" {
		t.Fatalf("response envelope = %+v", body)
	}
	data, ok := body.Data.(map[string]interface{})
	if !ok || data["name"] != "endpoint" {
		t.Fatalf("response data = %#v, want endpoint object", body.Data)
	}
}

func TestJSONRendererHandlerRendersEndpointError(t *testing.T) {
	wantErr := NewError("missing", 4040)
	formatter := &recordingJsonRender{}
	endpoint := seed.NewEndpoint(func(_ context.Context, _ seed.Request) (renderInput, error) {
		return renderInput{Name: "discarded"}, wantErr
	})
	handler := (JSONRenderer{Formatter: formatter}).Handler(endpoint).Handler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if !errors.Is(formatter.err, wantErr) {
		t.Fatalf("formatter error = %v, want %v", formatter.err, wantErr)
	}
	if got := formatter.data.(renderInput); got != (renderInput{}) {
		t.Fatalf("formatter data = %+v, want zero value", got)
	}
}

func TestJSONRendererUsesDefaultFormatterWhenUnset(t *testing.T) {
	previous := DefaultJsonRender
	DefaultJsonRender = nil
	t.Cleanup(func() { DefaultJsonRender = previous })

	response := (JSONRenderer{}).Render(context.Background(), "ok", nil)
	recorder := httptest.NewRecorder()
	if err := response.WriteTo(recorder); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

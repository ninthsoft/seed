package render

import (
	"context"
	"net/http"

	"github.com/ninthsoft/seed"
)

type jsonTmpl struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

var DefaultJsonRender JsonRender = defaultJsonRender{}

type JsonRender interface {
	Format(ctx context.Context, data interface{}, err error) (int, interface{})
}

type defaultJsonRender struct {
}

func (r defaultJsonRender) Format(ctx context.Context, data interface{}, err error) (int, interface{}) {
	var resp = jsonTmpl{
		Code: 0,
		Msg:  "success",
		Data: data,
	}
	if e, ok := err.(Error); ok {
		resp.Code = e.Code()
		resp.Msg = e.Error()
	}
	return http.StatusOK, resp
}

var JSON = func(ctx context.Context, data interface{}, err error) (r seed.Response) {
	return seed.JsonResponse(DefaultJsonRender.Format(ctx, data, err))
}

// JSONRenderer adapts a JSON renderer to typed endpoints without requiring
// endpoint data to be erased to interface{} by application code.
type JSONRenderer struct {
	Formatter JsonRender
}

// Render formats typed data as a JSON response.
func (r JSONRenderer) Render[T any](ctx context.Context, data T, err error) seed.Response {
	formatter := r.Formatter
	if formatter == nil {
		formatter = DefaultJsonRender
	}
	if formatter == nil {
		formatter = defaultJsonRender{}
	}
	status, payload := formatter.Format(ctx, data, err)
	return seed.JsonResponse(status, payload)
}

// Handler adapts a typed endpoint to the existing HandlerFunc API using this
// renderer.
func (r JSONRenderer) Handler[T any](endpoint seed.Endpoint[T]) seed.HandlerFunc {
	return endpoint.Handler(func(ctx context.Context, data T, err error) seed.Response {
		return r.Render(ctx, data, err)
	})
}

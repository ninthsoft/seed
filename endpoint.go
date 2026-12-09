package seed

import (
	"context"
	"errors"
	"net/http"
)

// EndpointFunc handles a request and returns a typed result.
type EndpointFunc[T any] func(ctx context.Context, req Request) (T, error)

// Endpoint is a typed request-processing pipeline. Its generic methods allow
// transformations to remain attached to the endpoint while changing the
// result type at each step.
type Endpoint[T any] struct {
	handler EndpointFunc[T]
}

// NewEndpoint creates a typed endpoint from a request handler.
func NewEndpoint[T any](handler EndpointFunc[T]) Endpoint[T] {
	return Endpoint[T]{handler: handler}
}

// Map transforms a successful endpoint result while preserving errors.
func (e Endpoint[T]) Map[U any](mapResult func(T) U) Endpoint[U] {
	return Endpoint[U]{handler: func(ctx context.Context, req Request) (U, error) {
		var zero U
		if mapResult == nil {
			return zero, errors.New("seed: nil endpoint map function")
		}
		value, err := e.run(ctx, req)
		if err != nil {
			return zero, err
		}
		return mapResult(value), nil
	}}
}

// FlatMap transforms a successful result using the request context and allows
// the next stage to return an error.
func (e Endpoint[T]) FlatMap[U any](next func(context.Context, Request, T) (U, error)) Endpoint[U] {
	return Endpoint[U]{handler: func(ctx context.Context, req Request) (U, error) {
		var zero U
		if next == nil {
			return zero, errors.New("seed: nil endpoint flat-map function")
		}
		value, err := e.run(ctx, req)
		if err != nil {
			return zero, err
		}
		return next(ctx, req, value)
	}}
}

// Handler adapts the typed endpoint to the existing HandlerFunc API.
// The renderer receives the zero value of T when the endpoint returns an error.
func (e Endpoint[T]) Handler(renderer func(context.Context, T, error) Response) HandlerFunc {
	return func(ctx context.Context, req Request) Response {
		var zero T
		if renderer == nil {
			return NopResponse(http.StatusInternalServerError)
		}
		value, err := e.run(ctx, req)
		if err != nil {
			value = zero
		}
		return renderer(ctx, value, err)
	}
}

func (e Endpoint[T]) run(ctx context.Context, req Request) (T, error) {
	var zero T
	if e.handler == nil {
		return zero, errors.New("seed: nil endpoint handler")
	}
	return e.handler(ctx, req)
}

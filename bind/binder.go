package bind

import "github.com/ninthsoft/seed"

// Binder binds a request using a selected input source.
type Binder struct {
	request  seed.Request
	bindType BindType
}

// NewBinder creates a typed decoder. JSON is used when no bind type is given.
func NewBinder(request seed.Request, bindTypes ...BindType) Binder {
	bindType := JSON
	if len(bindTypes) > 0 {
		bindType = bindTypes[0]
	}
	return Binder{request: request, bindType: bindType}
}

// Decode binds and validates the request as T.
func (b Binder) Decode[T any]() (T, error) {
	var value T
	if err := Should(b.request, &value, b.bindType); err != nil {
		return value, err
	}
	return value, nil
}

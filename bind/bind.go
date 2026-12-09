package bind

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/gookit/validate"
	"github.com/gorilla/schema"
	"github.com/ninthsoft/seed"
	"github.com/ninthsoft/seed/render"
)

type BindType int

const (
	JSON BindType = iota
	Query
	Form
	PostForm
	MultipartForm
)

var decoder = schema.NewDecoder()

func Should(r seed.Request, dst interface{}, bts ...BindType) (err error) {
	if dst == nil || reflect.ValueOf(dst).Kind() != reflect.Ptr || reflect.ValueOf(dst).IsNil() {
		return render.NewError("dst must be a non-nil pointer", 4000)
	}
	var bt = JSON
	if len(bts) > 0 {
		bt = bts[0]
	}
	if r == nil || r.HTTPRequest() == nil {
		return render.NewError("request cannot be nil", 4000)
	}
	var request = r.HTTPRequest()
	if request.URL == nil {
		return render.NewError("request URL cannot be nil", 4000)
	}
	var values = request.URL.Query()
	switch bt {
	case JSON:
		if err = r.JsonUnmarshal(dst); err != nil {
			return render.NewError(err.Error(), 4000)
		}
		if v := validate.Struct(dst); !v.Validate() {
			return render.NewError(v.Errors.String(), 4000)
		}
		return nil
	case Query:
		// Query values were initialized above.
	case Form:
		if err = request.ParseForm(); err != nil {
			return render.NewError(err.Error(), 4000)
		}
		values = request.Form
	case PostForm:
		if err = request.ParseForm(); err != nil {
			return render.NewError(err.Error(), 4000)
		}
		values = request.PostForm
	case MultipartForm:
		if err = request.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return render.NewError(err.Error(), 4000)
		}
		if request.MultipartForm == nil {
			return render.NewError("request is not a multipart form", 4000)
		}
		values = request.MultipartForm.Value
	default:
		return render.NewError(fmt.Sprintf("unsupported bind type %d", bt), 4000)
	}
	if err = decoder.Decode(dst, values); err == nil {
		if v := validate.Struct(dst); !v.Validate() {
			return render.NewError(v.Errors.String(), 4000)
		}
		return
	}
	return render.NewError(err.Error(), 4000)
}

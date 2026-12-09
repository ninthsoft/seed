package seed

import (
	"encoding/json"
	"net/http"
	"strconv"
)

const (
	// HeaderContentType  HTTP Header 中 Content-Type 的 Key
	HeaderContentType = "Content-Type"

	// HeaderContentLength HTTP Header 中 Content-Length 的 Key
	HeaderContentLength = "Content-Length"
)

type Response interface {
	WriteTo(w http.ResponseWriter) error
}

type jsonResponse struct {
	statusCode int
	data       interface{}
}

func (j *jsonResponse) WriteTo(w http.ResponseWriter) error {
	return writeJSONTo(w, j.statusCode, j.data)
}

var _ Response = &jsonResponse{}

// JsonResponse 返回JsonResponse
func JsonResponse(statusCode int, data interface{}) Response {
	return &jsonResponse{statusCode: statusCode, data: data}
}

func writeJSONTo(w http.ResponseWriter, statusCode int, data interface{}) error {
	bs, err := json.Marshal(data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return err
	}
	writeHeaderIfNot(w.Header(), "application/json; charset=utf-8", strconv.Itoa(len(bs)))
	if statusCode == 0 {
		statusCode = http.StatusOK
	}
	w.WriteHeader(statusCode)
	_, err = w.Write(bs)
	return err
}

type nopResponse struct {
	statusCode int
}

func (n *nopResponse) WriteTo(w http.ResponseWriter) error {
	statusCode := n.statusCode
	if statusCode == 0 {
		statusCode = http.StatusOK
	}
	w.WriteHeader(statusCode)
	return nil
}

var _ Response = &nopResponse{}

// NopResponse 返回一个nopResponse
func NopResponse(statusCode int) Response {
	return &nopResponse{statusCode: statusCode}
}

type htmlResponse struct {
	statusCode int
	html       string
}

func (h *htmlResponse) WriteTo(w http.ResponseWriter) error {
	var bs = []byte(h.html)
	writeHeaderIfNot(w.Header(), "text/html; charset=utf-8", strconv.Itoa(len(bs)))
	statusCode := h.statusCode
	if statusCode == 0 {
		statusCode = http.StatusOK
	}
	w.WriteHeader(statusCode)

	var _, err = w.Write(bs)
	return err
}

var _ Response = &htmlResponse{}

func HtmlResponse(statusCode int, html string) Response {
	return &htmlResponse{statusCode: statusCode, html: html}
}

func writeHeaderIfNot(h http.Header, contentType, contentLen string) {
	if _, has := h[HeaderContentType]; !has {
		h[HeaderContentType] = []string{contentType}
	}
	h[HeaderContentLength] = []string{contentLen}
}

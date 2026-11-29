package ngamux

import (
	"html/template"
	"maps"
	"net/http"

	"github.com/ngamux/ngamux/json"
)

// Response define single response manager
type Response struct {
	http.ResponseWriter
	status int
}

// Res needs http.ResponseWriter and returns *Response object
func Res(rw http.ResponseWriter) *Response {
	return &Response{
		ResponseWriter: rw,
	}
}

func (r Response) statusSafe() int {
	status := r.status
	if status == 0 {
		status = http.StatusOK
	}

	return status
}

// Status write status code
func (r *Response) Status(status int) *Response {
	r.status = status
	return r
}

// Text writes text/plain data with simple string as response body
func (r *Response) Text(data string) {
	maps.Copy(r.Header(), headerContentTypeText)
	r.WriteHeader(r.statusSafe())
	if sw, ok := r.ResponseWriter.(interface{ WriteString(string) (int, error) }); ok {
		_, _ = sw.WriteString(data)
	} else {
		_, _ = r.Write([]byte(data))
	}
}

// JSON write application/json data with json encoded string as response body
func (r *Response) JSON(data any) {
	b, err := json.Marshal(data)
	if err != nil {
		http.Error(r, "ngamux: "+err.Error(), http.StatusInternalServerError)
		return
	}

	maps.Copy(r.Header(), headerContentTypeJSON)
	r.WriteHeader(r.statusSafe())
	_, _ = r.Write(b)
}

// HTML write text/html data with HTML string as response body
func (r *Response) HTML(path string, data any) {
	r.WriteHeader(r.statusSafe())
	r.Header().Set("Content-Type", "text/html; charset=utf-8")

	temp, err := template.ParseFiles(path)
	if err != nil {
		return
	}

	err = temp.Execute(r, data)
	if err != nil {
		return
	}
}

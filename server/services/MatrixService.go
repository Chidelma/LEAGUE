import (
	"io"
	"net/http"
	"strings"

	"league/challenge/matrix"
)

// @Service
type MatrixService struct{}

func (service *MatrixService) Echo(request *http.Request) *http.Response {
	return service.answer(request, (*matrix.Matrix).String)
}

func (service *MatrixService) Invert(request *http.Request) *http.Response {
	return service.answer(request, func(content *matrix.Matrix) string { return content.Invert().String() })
}

func (service *MatrixService) Flatten(request *http.Request) *http.Response {
	return service.answer(request, (*matrix.Matrix).Flatten)
}

func (service *MatrixService) Sum(request *http.Request) *http.Response {
	return service.answer(request, func(content *matrix.Matrix) string { return content.Sum().String() })
}

func (service *MatrixService) Multiply(request *http.Request) *http.Response {
	return service.answer(request, func(content *matrix.Matrix) string { return content.Multiply().String() })
}

func (service *MatrixService) answer(request *http.Request, operation func(*matrix.Matrix) string) *http.Response {
	content, failure := matrix.NewUpload(request).Matrix()
	if failure != nil {
		return service.text(http.StatusBadRequest, failure.Error()+"\n")
	}
	return service.text(http.StatusOK, operation(content))
}

func (service *MatrixService) text(status int, content string) *http.Response {
	header := http.Header{"Content-Type": {"text/plain; charset=utf-8"}, "X-Content-Type-Options": {"nosniff"}}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(content))}
}

import (
	"net/http"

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
	answer := matrix.NewAnswer(request)
	content, failure := matrix.NewUpload(request).Matrix()
	if failure != nil {
		return answer.Problem(http.StatusBadRequest, failure.Error())
	}
	return answer.Result(operation(content))
}

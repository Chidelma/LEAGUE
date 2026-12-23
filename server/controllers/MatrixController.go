import "net/http"

// @RequestRoute("")
// @Public
type MatrixController struct {
	// @Needs
	operations *MatrixService
}

// @PostRoute("/echo")
func (controller *MatrixController) PostEcho(request *http.Request) *http.Response {
	return controller.operations.Echo(request)
}

// @PostRoute("/invert")
func (controller *MatrixController) PostInvert(request *http.Request) *http.Response {
	return controller.operations.Invert(request)
}

// @PostRoute("/flatten")
func (controller *MatrixController) PostFlatten(request *http.Request) *http.Response {
	return controller.operations.Flatten(request)
}

// @PostRoute("/sum")
func (controller *MatrixController) PostSum(request *http.Request) *http.Response {
	return controller.operations.Sum(request)
}

// @PostRoute("/multiply")
func (controller *MatrixController) PostMultiply(request *http.Request) *http.Response {
	return controller.operations.Multiply(request)
}

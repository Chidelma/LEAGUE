import "net/http"

// @Test(MatrixTestSetup, {"partition":"tests"})
type MatrixServiceTest struct {
	behaviors *BehaviorContext
}

func (test *MatrixServiceTest) TestEveryOperationNeedsAFile() {
	service := &MatrixService{}
	request, _ := http.NewRequest(http.MethodPost, "http://localhost/", http.NoBody)
	Assert.Equals(http.StatusBadRequest, service.Echo(request).StatusCode)
	Assert.Equals(http.StatusBadRequest, service.Invert(request).StatusCode)
	Assert.Equals(http.StatusBadRequest, service.Flatten(request).StatusCode)
	Assert.Equals(http.StatusBadRequest, service.Sum(request).StatusCode)
	Assert.Equals(http.StatusBadRequest, service.Multiply(request).StatusCode)
}

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
)

// @Test(MatrixTestSetup, {"partition":"tests"})
type MatrixControllerTest struct {
	behaviors *BehaviorContext
}

func (test *MatrixControllerTest) TestAnswersEachOperation() {
	controller := &MatrixController{operations: &MatrixService{}}
	Assert.Equals("1,2\n3,4", test.read(controller.PostEcho(test.upload("1,2\n3,4"))))
	Assert.Equals("1,3\n2,4", test.read(controller.PostInvert(test.upload("1,2\n3,4"))))
	Assert.Equals("1,2,3,4", test.read(controller.PostFlatten(test.upload("1,2\n3,4"))))
	Assert.Equals("10", test.read(controller.PostSum(test.upload("1,2\n3,4"))))
	Assert.Equals("24", test.read(controller.PostMultiply(test.upload("1,2\n3,4"))))
}

func (test *MatrixControllerTest) TestRefusesABadMatrix() {
	answer := (&MatrixController{operations: &MatrixService{}}).PostSum(test.upload("1,2\na,4"))
	Assert.Equals(http.StatusBadRequest, answer.StatusCode)
	Assert.Equals("invalid matrix: invalid integer at position [1,0]: a\n", test.read(answer))
}

func (test *MatrixControllerTest) upload(content string) *http.Request {
	body := &bytes.Buffer{}
	form := multipart.NewWriter(body)
	part, _ := form.CreateFormFile("file", "matrix.csv")
	io.WriteString(part, content)
	form.Close()
	request := httptest.NewRequest(http.MethodPost, "/", body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	return request
}

func (test *MatrixControllerTest) read(answer *http.Response) string {
	content, _ := io.ReadAll(answer.Body)
	return string(content)
}

import (
	"io"
	"net/http"
)

// @Test(MatrixTestSetup, {"partition":"tests"})
type UploadErrorHandlerTest struct {
	behaviors *BehaviorContext
}

func (test *UploadErrorHandlerTest) TestNamesTheLimit() {
	answer := (&UploadErrorHandler{}).RefuseLargeBody(&BodyTooLarge{LimitBytes: 65536})
	content, _ := io.ReadAll(answer.Body)
	Assert.Equals(http.StatusRequestEntityTooLarge, answer.StatusCode)
	Assert.Equals("the upload is too large: the limit is 65536 bytes\n", string(content))
}

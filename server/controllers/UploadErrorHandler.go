import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// @ErrorHandler
type UploadErrorHandler struct{}

// @HandlesError
func (handler *UploadErrorHandler) RefuseLargeBody(failure *BodyTooLarge) *http.Response {
	message := fmt.Sprintf("the upload is too large: the limit is %d bytes\n", failure.LimitBytes)
	header := http.Header{"Content-Type": {"text/plain; charset=utf-8"}}
	body := io.NopCloser(strings.NewReader(message))
	return &http.Response{StatusCode: http.StatusRequestEntityTooLarge, Header: header, Body: body}
}

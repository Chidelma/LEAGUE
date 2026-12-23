import (
	"fmt"
	"net/http"

	"league/challenge/matrix"
)

// @ErrorHandler
type UploadErrorHandler struct{}

// @HandlesError
func (handler *UploadErrorHandler) RefuseLargeBody(failure *BodyTooLarge, request *http.Request) *http.Response {
	message := fmt.Sprintf("the upload is too large: the limit is %d bytes", failure.LimitBytes)
	return matrix.NewAnswer(request).Problem(http.StatusRequestEntityTooLarge, message)
}

package matrix

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
)

// Answer writes plain text for a form and JSON for a JSON request
type Answer struct {
	json bool
}

// NewAnswer takes the request that gets the answer
func NewAnswer(request *http.Request) *Answer {
	return &Answer{json: isJSON(request)}
}

// Result answers with the text of a finished operation
func (a *Answer) Result(text string) *http.Response {
	if a.json {
		return a.encode(http.StatusOK, text)
	}
	return a.response(http.StatusOK, "text/plain; charset=utf-8", text)
}

// Problem answers with a message that says what is wrong
func (a *Answer) Problem(status int, message string) *http.Response {
	if a.json {
		return a.encode(status, map[string]string{"message": message})
	}
	return a.response(status, "text/plain; charset=utf-8", message+"\n")
}

func (a *Answer) encode(status int, value any) *http.Response {
	// A string and a map of strings always have a JSON form
	content, _ := json.Marshal(value)
	return a.response(status, "application/json", string(content))
}

func (a *Answer) response(status int, contentType string, content string) *http.Response {
	header := http.Header{"Content-Type": {contentType}, "X-Content-Type-Options": {"nosniff"}}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(content))}
}

func isJSON(request *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	return err == nil && mediaType == "application/json"
}

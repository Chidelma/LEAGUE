package matrix

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAnswers tests that the answer has the format of the request
func TestAnswers(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		result      string
		problem     string
	}{
		{"Form", "multipart/form-data; boundary=a", "1,2\n3,4", "bad\n"},
		{"JSON", "application/json; charset=utf-8", `"1,2\n3,4"`, `{"message":"bad"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "/echo", nil)
			request.Header.Set("Content-Type", tt.contentType)
			answer := NewAnswer(request)
			if got := read(t, answer.Result("1,2\n3,4"), http.StatusOK); got != tt.result {
				t.Errorf("Result() = %q, want %q", got, tt.result)
			}
			if got := read(t, answer.Problem(http.StatusBadRequest, "bad"), http.StatusBadRequest); got != tt.problem {
				t.Errorf("Problem() = %q, want %q", got, tt.problem)
			}
		})
	}
}

// TestJSONUpload tests a file that comes as the text of a JSON body
func TestJSONUpload(t *testing.T) {
	tests := map[string]string{
		`{"content":"1,2\n3,4"}`: "1,2,3,4",
		`{"content":"1,2\n3"}`:   "error parsing CSV: line 2 does not have the same number of values as line 1",
		`{"file":"matrix.csv"}`:  "invalid matrix: empty matrix",
		`{"content":1`:           "error reading file: unexpected EOF",
	}

	for body, want := range tests {
		request := httptest.NewRequest("POST", "/flatten", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if got := flatten(NewUpload(request)); got != want {
			t.Errorf("%s: got %q, want %q", body, got, want)
		}
	}
}

func flatten(upload *Upload) string {
	matrix, err := upload.Matrix()
	if err != nil {
		return err.Error()
	}
	return matrix.Flatten()
}

func read(t *testing.T, response *http.Response, status int) string {
	content, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != status {
		t.Fatalf("got status %d and error %v, want status %d", response.StatusCode, err, status)
	}
	return string(content)
}

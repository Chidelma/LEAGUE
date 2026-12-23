package matrix

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Helper function to create a test file upload request
func createTestRequest(t *testing.T, content string, endpoint string) *http.Request {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	part, err := w.CreateFormFile("file", "matrix.csv")
	if err != nil {
		t.Fatal(err)
	}

	_, err = io.Copy(part, strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	w.Close()

	req := httptest.NewRequest("POST", endpoint, &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

// TestMatrixOperations tests all matrix operations
func TestMatrixOperations(t *testing.T) {
	operations := map[string]func(*Matrix) string{
		"/echo":     func(m *Matrix) string { return m.String() },
		"/invert":   func(m *Matrix) string { return m.Invert().String() },
		"/flatten":  func(m *Matrix) string { return m.Flatten() },
		"/sum":      func(m *Matrix) string { return m.Sum().String() },
		"/multiply": func(m *Matrix) string { return m.Multiply().String() },
	}
	tests := []struct {
		name     string
		input    string
		endpoint string
		want     string
	}{
		{
			name:     "Echo 3x3",
			input:    "1,2,3\n4,5,6\n7,8,9",
			endpoint: "/echo",
			want:     "1,2,3\n4,5,6\n7,8,9",
		},
		{
			name:     "Invert 3x3",
			input:    "1,2,3\n4,5,6\n7,8,9",
			endpoint: "/invert",
			want:     "1,4,7\n2,5,8\n3,6,9",
		},
		{
			name:     "Flatten 3x3",
			input:    "1,2,3\n4,5,6\n7,8,9",
			endpoint: "/flatten",
			want:     "1,2,3,4,5,6,7,8,9",
		},
		{
			name:     "Sum 3x3",
			input:    "1,2,3\n4,5,6\n7,8,9",
			endpoint: "/sum",
			want:     "45",
		},
		{
			name:     "Multiply 3x3",
			input:    "1,2,3\n4,5,6\n7,8,9",
			endpoint: "/multiply",
			want:     "362880",
		},
		{
			name:     "Echo 2x2",
			input:    "1,2\n3,4",
			endpoint: "/echo",
			want:     "1,2\n3,4",
		},
		{
			name:     "Echo 1x1",
			input:    "1",
			endpoint: "/echo",
			want:     "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matrix, err := NewUpload(createTestRequest(t, tt.input, tt.endpoint)).Matrix()
			if err != nil {
				t.Fatalf("Matrix() failed: %v", err)
			}
			if got := operations[tt.endpoint](matrix); got != tt.want {
				t.Errorf("got %v want %v", got, tt.want)
			}
		})
	}
}

// TestInvalidInputs tests error handling for various invalid inputs
func TestInvalidInputs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		endpoint string
		want     string
	}{
		{
			name:     "Non-square matrix",
			input:    "1,2\n3,4,5",
			endpoint: "/echo",
			want:     "error parsing CSV: ",
		},
		{
			name:     "Empty matrix",
			input:    "",
			endpoint: "/echo",
			want:     "invalid matrix: empty matrix",
		},
		{
			name:     "Invalid number",
			input:    "1,2\na,4",
			endpoint: "/echo",
			want:     "invalid matrix: invalid integer at position [1,0]: a",
		},
		{
			name:     "Missing columns",
			input:    "1,2\n3",
			endpoint: "/echo",
			want:     "error parsing CSV: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewUpload(createTestRequest(t, tt.input, tt.endpoint)).Matrix()
			if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
				t.Errorf("got error %v want %v", err, tt.want)
			}
		})
	}
}

// TestUnevenLineMessage tests that a line of another length is named in plain words
func TestUnevenLineMessage(t *testing.T) {
	_, err := NewUpload(createTestRequest(t, "1,2\n3", "/echo")).Matrix()

	want := "error parsing CSV: line 2 does not have the same number of values as line 1"
	if err == nil || err.Error() != want {
		t.Errorf("got error %v want %v", err, want)
	}
}

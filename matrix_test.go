package main

import (
	"bytes"
	"fmt"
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
			req := createTestRequest(t, tt.input, tt.endpoint)
			rr := httptest.NewRecorder()
			
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch tt.endpoint {
				case "/echo":
					handleMatrix(w, r, func(m *Matrix) string { return m.String() })
				case "/invert":
					handleMatrix(w, r, func(m *Matrix) string { return m.Invert().String() })
				case "/flatten":
					handleMatrix(w, r, func(m *Matrix) string { return m.Flatten() })
				case "/sum":
					handleMatrix(w, r, func(m *Matrix) string { return fmt.Sprintf("%d", m.Sum()) })
				case "/multiply":
					handleMatrix(w, r, func(m *Matrix) string { return fmt.Sprintf("%d", m.Multiply()) })
				}
			})

			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != http.StatusOK {
				t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
			}

			if strings.TrimSpace(rr.Body.String()) != strings.TrimSpace(tt.want) {
				t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), tt.want)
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
		wantCode int
	}{
		{
			name:     "Non-square matrix",
			input:    "1,2\n3,4,5",
			endpoint: "/echo",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "Empty matrix",
			input:    "",
			endpoint: "/echo",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "Invalid number",
			input:    "1,2\na,4",
			endpoint: "/echo",
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "Missing columns",
			input:    "1,2\n3",
			endpoint: "/echo",
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := createTestRequest(t, tt.input, tt.endpoint)
			rr := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handleMatrix(w, r, func(m *Matrix) string { return m.String() })
			})

			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.wantCode {
				t.Errorf("handler returned wrong status code: got %v want %v", status, tt.wantCode)
			}
		})
	}
}

// TestMatrix tests the Matrix struct methods directly
func TestMatrix(t *testing.T) {
	csvData := [][]string{
		{"1", "2"},
		{"3", "4"},
	}

	matrix, err := NewMatrix(csvData)
	if err != nil {
		t.Fatalf("Failed to create matrix: %v", err)
	}

	t.Run("Test String", func(t *testing.T) {
		want := "1,2\n3,4"
		if got := matrix.String(); got != want {
			t.Errorf("String() = %v, want %v", got, want)
		}
	})

	t.Run("Test Invert", func(t *testing.T) {
		want := "1,3\n2,4"
		if got := matrix.Invert().String(); got != want {
			t.Errorf("Invert() = %v, want %v", got, want)
		}
	})

	t.Run("Test Flatten", func(t *testing.T) {
		want := "1,2,3,4"
		if got := matrix.Flatten(); got != want {
			t.Errorf("Flatten() = %v, want %v", got, want)
		}
	})

	t.Run("Test Sum", func(t *testing.T) {
		want := 10
		if got := matrix.Sum(); got != want {
			t.Errorf("Sum() = %v, want %v", got, want)
		}
	})

	t.Run("Test Multiply", func(t *testing.T) {
		want := 24
		if got := matrix.Multiply(); got != want {
			t.Errorf("Multiply() = %v, want %v", got, want)
		}
	})
}

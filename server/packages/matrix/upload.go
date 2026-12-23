package matrix

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Upload is a CSV file from the client: the form field "file", or the field "content" of a JSON body
type Upload struct {
	request *http.Request
}

// NewUpload takes the request that holds the file
func NewUpload(request *http.Request) *Upload {
	return &Upload{request: request}
}

// Matrix reads the sent file. It never opens a path that the client names
func (u *Upload) Matrix() (*Matrix, error) {
	records, err := u.records()
	if err != nil {
		return nil, err
	}

	matrix, err := NewMatrix(records)
	if err != nil {
		return nil, fmt.Errorf("invalid matrix: %w", err)
	}

	return matrix, nil
}

func (u *Upload) records() ([][]string, error) {
	file, err := u.open()
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error parsing CSV: %w", err)
	}

	return records, nil
}

func (u *Upload) open() (io.ReadCloser, error) {
	if isJSON(u.request) {
		return u.openJSON()
	}
	file, _, err := u.request.FormFile("file")
	return file, err
}

func (u *Upload) openJSON() (io.ReadCloser, error) {
	var body struct {
		Content string `json:"content"`
	}
	err := json.NewDecoder(u.request.Body).Decode(&body)
	return io.NopCloser(strings.NewReader(body.Content)), err
}

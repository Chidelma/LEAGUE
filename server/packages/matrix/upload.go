package matrix

import (
	"encoding/csv"
	"fmt"
	"net/http"
)

// Upload is a form with a CSV file in the field "file"
type Upload struct {
	request *http.Request
}

// NewUpload takes the request that holds the form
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
	file, _, err := u.request.FormFile("file")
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

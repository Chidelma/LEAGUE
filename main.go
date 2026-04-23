package main

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Matrix represents a square matrix of integers
type Matrix struct {
	data [][]int
	size int
}

// NewMatrix creates and validates a Matrix from CSV records
func NewMatrix(records [][]string) (*Matrix, error) {
	if len(records) == 0 {
		return nil, fmt.Errorf("empty matrix")
	}

	size := len(records)
	for _, row := range records {
		if len(row) != size {
			return nil, fmt.Errorf("matrix must be square: got %d rows and %d columns", size, len(row))
		}
	}

	matrix := &Matrix{
		data: make([][]int, size),
		size: size,
	}

	for i, row := range records {
		matrix.data[i] = make([]int, size)
		for j, val := range row {
			num, err := strconv.Atoi(val)
			if err != nil {
				return nil, fmt.Errorf("invalid integer at position [%d,%d]: %s", i, j, val)
			}
			matrix.data[i][j] = num
		}
	}

	return matrix, nil
}

// String returns the matrix in CSV format
func (m *Matrix) String() string {
	var sb strings.Builder
	for i, row := range m.data {
		for j, val := range row {
			if j > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(strconv.Itoa(val))
		}
		if i < len(m.data)-1 {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// Invert returns a new matrix with rows and columns swapped
func (m *Matrix) Invert() *Matrix {
	result := &Matrix{
		data: make([][]int, m.size),
		size: m.size,
	}

	for i := 0; i < m.size; i++ {
		result.data[i] = make([]int, m.size)
		for j := 0; j < m.size; j++ {
			result.data[i][j] = m.data[j][i]
		}
	}

	return result
}

// Flatten returns all values as a comma-separated string
func (m *Matrix) Flatten() string {
	var values []string
	for _, row := range m.data {
		for _, val := range row {
			values = append(values, strconv.Itoa(val))
		}
	}
	return strings.Join(values, ",")
}

// Sum returns the sum of all values
func (m *Matrix) Sum() int {
	sum := 0
	for _, row := range m.data {
		for _, val := range row {
			sum += val
		}
	}
	return sum
}

// Multiply returns the product of all values
func (m *Matrix) Multiply() int {
	product := 1
	for _, row := range m.data {
		for _, val := range row {
			product *= val
		}
	}
	return product
}

// handleMatrix processes the uploaded file and executes the requested operation
func handleMatrix(w http.ResponseWriter, r *http.Request, op func(*Matrix) string) {
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, fmt.Sprintf("error reading file: %s", err), http.StatusBadRequest)
		return
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		http.Error(w, fmt.Sprintf("error parsing CSV: %s", err), http.StatusBadRequest)
		return
	}

	matrix, err := NewMatrix(records)
	if err != nil {
		http.Error(w, fmt.Sprintf("invalid matrix: %s", err), http.StatusBadRequest)
		return
	}

	fmt.Fprint(w, op(matrix))
}

func main() {
	// Echo endpoint (given)
	http.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		handleMatrix(w, r, func(m *Matrix) string {
			return m.String()
		})
	})

	// Invert endpoint
	http.HandleFunc("/invert", func(w http.ResponseWriter, r *http.Request) {
		handleMatrix(w, r, func(m *Matrix) string {
			return m.Invert().String()
		})
	})

	// Flatten endpoint
	http.HandleFunc("/flatten", func(w http.ResponseWriter, r *http.Request) {
		handleMatrix(w, r, func(m *Matrix) string {
			return m.Flatten()
		})
	})

	// Sum endpoint
	http.HandleFunc("/sum", func(w http.ResponseWriter, r *http.Request) {
		handleMatrix(w, r, func(m *Matrix) string {
			return strconv.Itoa(m.Sum())
		})
	})

	// Multiply endpoint
	http.HandleFunc("/multiply", func(w http.ResponseWriter, r *http.Request) {
		handleMatrix(w, r, func(m *Matrix) string {
			return strconv.Itoa(m.Multiply())
		})
	})

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}

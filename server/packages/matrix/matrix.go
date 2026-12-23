package matrix

import (
	"fmt"
	"math/big"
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
			num, err := strconv.Atoi(strings.TrimSpace(val))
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

// Sum returns the sum of all values. It cannot overflow
func (m *Matrix) Sum() *big.Int {
	sum := big.NewInt(0)
	for _, row := range m.data {
		for _, val := range row {
			sum.Add(sum, big.NewInt(int64(val)))
		}
	}
	return sum
}

// Multiply returns the product of all values. It cannot overflow
func (m *Matrix) Multiply() *big.Int {
	product := big.NewInt(1)
	for _, row := range m.data {
		for _, val := range row {
			product.Mul(product, big.NewInt(int64(val)))
		}
	}
	return product
}

package matrix

import (
	"math/big"
	"testing"
)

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
		want := int64(10)
		if got := matrix.Sum(); got.Cmp(big.NewInt(want)) != 0 {
			t.Errorf("Sum() = %v, want %v", got, want)
		}
	})

	t.Run("Test Multiply", func(t *testing.T) {
		want := int64(24)
		if got := matrix.Multiply(); got.Cmp(big.NewInt(want)) != 0 {
			t.Errorf("Multiply() = %v, want %v", got, want)
		}
	})
}

// TestLargeResults tests results that do not fit in 64 bits
func TestLargeResults(t *testing.T) {
	matrix, err := NewMatrix([][]string{
		{"9223372036854775807", "9223372036854775807"},
		{"2", "1"},
	})
	if err != nil {
		t.Fatalf("Failed to create matrix: %v", err)
	}
	if got, want := matrix.Sum().String(), "18446744073709551617"; got != want {
		t.Errorf("Sum() = %v, want %v", got, want)
	}
	if got, want := matrix.Multiply().String(), "170141183460469231694656175480419024898"; got != want {
		t.Errorf("Multiply() = %v, want %v", got, want)
	}
}

// TestSpaces tests values with spaces around them
func TestSpaces(t *testing.T) {
	matrix, err := NewMatrix([][]string{{" 1", "2 "}, {"3", " 4 "}})
	if err != nil {
		t.Fatalf("Failed to create matrix: %v", err)
	}
	if got, want := matrix.Flatten(), "1,2,3,4"; got != want {
		t.Errorf("Flatten() = %v, want %v", got, want)
	}
}

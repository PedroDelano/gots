package matrix

import (
	"fmt"
	"math"
)

// newFilled returns an r x c matrix in storage of its own whose value (i, j)
// is g(i, j). The sizes are already known to be non-negative.
func newFilled(r, c int, g func(i, j int) float64) Matrix {
	m := Matrix{nrow: r, ncol: c, data: make([]float64, r*c)}
	for i := range r {
		for j := range c {
			m.data[i*c+j] = g(i, j)
		}
	}
	return m
}

// checkDims stops the program when a size is negative.
func checkDims(sizes ...int) {
	for _, s := range sizes {
		if s < 0 {
			panic("matrix: negative dimensions are not allowed")
		}
	}
}

// Array returns a new matrix holding a copy of rows, as np.array of a 2-D
// list. Rows of different lengths are refused, naming the first row whose
// length differs from row 0's. No rows give a 0 x 0 matrix.
func Array(rows [][]float64) (Matrix, error) {
	if len(rows) == 0 {
		return Matrix{nrow: 0, ncol: 0, data: []float64{}}, nil
	}
	c := len(rows[0])
	for i, row := range rows {
		if len(row) != c {
			return Matrix{}, fmt.Errorf("matrix: inhomogeneous shape: row %d has %d values, row 0 has %d", i, len(row), c)
		}
	}
	return newFilled(len(rows), c, func(i, j int) float64 { return rows[i][j] }), nil
}

// Full returns an r x c matrix with every value v, as np.full.
func Full(r, c int, v float64) Matrix {
	checkDims(r, c)
	return newFilled(r, c, func(int, int) float64 { return v })
}

// Zeros returns an r x c matrix of zeros, as np.zeros.
func Zeros(r, c int) Matrix { return Full(r, c, 0) }

// Ones returns an r x c matrix of ones, as np.ones.
func Ones(r, c int) Matrix { return Full(r, c, 1) }

// Eye returns an n x m matrix with ones on the k-th diagonal and zeros
// elsewhere, as np.eye(n, m, k): k > 0 above the main diagonal, k < 0 below.
func Eye(n, m, k int) Matrix {
	checkDims(n, m)
	return newFilled(n, m, func(i, j int) float64 {
		if j-i == k {
			return 1
		}
		return 0
	})
}

// Identity returns the n x n identity matrix, as np.identity.
func Identity(n int) Matrix { return Eye(n, n, 0) }

// Arange returns one row of the values start, start+step, ... stopping
// before stop, as np.arange: max(0, ceil((stop-start)/step)) values.
func Arange(start, stop, step float64) Matrix {
	if step == 0 {
		panic("matrix: arange step must not be zero")
	}
	n := 0
	if count := math.Ceil((stop - start) / step); count > 0 {
		n = int(count)
	}
	return newFilled(1, n, func(_, j int) float64 { return start + float64(j)*step })
}

// Linspace returns one row of num evenly spaced values from start to stop,
// both included and the last exactly stop, as np.linspace.
func Linspace(start, stop float64, num int) Matrix {
	if num < 0 {
		panic(fmt.Sprintf("matrix: number of samples, %d, must be non-negative", num))
	}
	if num == 1 {
		return newFilled(1, 1, func(int, int) float64 { return start })
	}
	step := (stop - start) / float64(num-1)
	m := newFilled(1, num, func(_, j int) float64 { return start + float64(j)*step })
	if num > 1 {
		m.data[num-1] = stop
	}
	return m
}

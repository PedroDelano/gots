package matrix

import "fmt"

// broadcastDim is the result size of one dimension: the other size when one
// is 1, otherwise the common size; ok is false when they do not broadcast.
func broadcastDim(a, b int) (int, bool) {
	switch {
	case a == b || b == 1:
		return a, true
	case a == 1:
		return b, true
	}
	return 0, false
}

// at1 is position i of a dimension of size n, a size-1 dimension being read
// at its only position.
func at1(n, i int) int {
	if n == 1 {
		return 0
	}
	return i
}

// pairwise applies op at each position of a and b broadcast together.
func pairwise(a, b Matrix, op func(x, y float64) float64) (Matrix, error) {
	r, okr := broadcastDim(a.nrow, b.nrow)
	c, okc := broadcastDim(a.ncol, b.ncol)
	if !okr || !okc {
		return Matrix{}, fmt.Errorf("matrix: operands could not be broadcast together with shapes (%d, %d) (%d, %d)",
			a.nrow, a.ncol, b.nrow, b.ncol)
	}
	return newFilled(r, c, func(i, j int) float64 {
		x := a.data[at1(a.nrow, i)*a.ncol+at1(a.ncol, j)]
		y := b.data[at1(b.nrow, i)*b.ncol+at1(b.ncol, j)]
		return op(x, y)
	}), nil
}

func add(x, y float64) float64 { return x + y }
func sub(x, y float64) float64 { return x - y }
func mul(x, y float64) float64 { return x * y }
func div(x, y float64) float64 { return x / y }

// Add returns a + b value by value with NumPy broadcasting.
func Add(a, b Matrix) (Matrix, error) { return pairwise(a, b, add) }

// Sub returns a - b value by value with NumPy broadcasting.
func Sub(a, b Matrix) (Matrix, error) { return pairwise(a, b, sub) }

// Mul returns a * b value by value with NumPy broadcasting.
func Mul(a, b Matrix) (Matrix, error) { return pairwise(a, b, mul) }

// Div returns a / b value by value with NumPy broadcasting; x/0 is ±Inf or NaN.
func Div(a, b Matrix) (Matrix, error) { return pairwise(a, b, div) }

// numberForm returns a new matrix of m's shape holding op(value, x).
func (m Matrix) numberForm(x float64, op func(x, y float64) float64) Matrix {
	return newFilled(m.nrow, m.ncol, func(i, j int) float64 { return op(m.data[i*m.ncol+j], x) })
}

// AddScalar returns a new matrix with x added to every value.
func (m Matrix) AddScalar(x float64) Matrix { return m.numberForm(x, add) }

// SubScalar returns a new matrix with x subtracted from every value.
func (m Matrix) SubScalar(x float64) Matrix { return m.numberForm(x, sub) }

// MulScalar returns a new matrix with every value multiplied by x.
func (m Matrix) MulScalar(x float64) Matrix { return m.numberForm(x, mul) }

// DivScalar returns a new matrix with every value divided by x.
func (m Matrix) DivScalar(x float64) Matrix { return m.numberForm(x, div) }

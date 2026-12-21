// Package polyfit fits polynomials to points by least squares, evaluates
// them, and fits the polynomial trend of a time series, as numpy.polyfit and
// numpy.polyval do.
package polyfit

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"example.com/matrix"
)

// Polyfit returns the deg+1 coefficients, highest power first, of the
// polynomial that minimises the sum of squared residuals at the points
// (x, y), as numpy.polyfit(x, y, deg). Refused, in this order: deg < 0; no
// points; x and y of different lengths; x values that cannot determine the
// coefficients.
func Polyfit(x, y []float64, deg int) ([]float64, error) {
	if err := checkFit(x, y, deg); err != nil {
		return nil, err
	}
	cols := design(x, deg)
	norms := scaleColumns(cols)
	if !fullRank(cols, norms, len(x)) {
		return nil, notDetermined(deg)
	}
	c := leastSquares(cols, append([]float64(nil), y...))
	for j := range c {
		c[j] /= norms[j]
	}
	return c, nil
}

// checkFit refuses a request by the first rule it breaks.
func checkFit(x, y []float64, deg int) error {
	switch {
	case deg < 0:
		return errors.New("polyfit: expected deg >= 0")
	case len(x) == 0:
		return errors.New("polyfit: expected non-empty vector for x")
	case len(x) != len(y):
		return errors.New("polyfit: expected x and y to have same length")
	case distinct(x) <= deg:
		return notDetermined(deg)
	}
	return nil
}

func notDetermined(deg int) error {
	return fmt.Errorf("polyfit: the x values cannot determine %d coefficients", deg+1)
}

// distinct counts the different values of x.
func distinct(x []float64) int {
	seen := make(map[float64]bool, len(x))
	for _, v := range x {
		seen[v] = true
	}
	return len(seen)
}

// design returns the design matrix column by column: column j holds
// x^(deg-j) for each x.
func design(x []float64, deg int) [][]float64 {
	m := matrix.Zeros(deg+1, len(x))
	for i, v := range x {
		p := 1.0
		for j := deg; j >= 0; j-- {
			m.Set(j, i, p)
			p *= v
		}
	}
	return m.ToRows()
}

// scaleColumns scales each column to unit length and returns the lengths.
func scaleColumns(cols [][]float64) []float64 {
	norms := make([]float64, len(cols))
	for j, col := range cols {
		norms[j] = math.Sqrt(dot(col, col))
		for i := range col {
			col[i] /= norms[j]
		}
	}
	return norms
}

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// fullRank is NumPy's test: no column of zero length, and no singular value
// of the scaled design at or below n·eps times the largest.
func fullRank(cols [][]float64, norms []float64, n int) bool {
	if !usable(norms) {
		return false
	}
	s := singularValues(cols)
	return slices.Min(s) > float64(n)*0x1p-52*slices.Max(s)
}

// usable is whether every column length is positive and finite.
func usable(norms []float64) bool {
	for _, l := range norms {
		if !(l > 0 && !math.IsInf(l, 0)) {
			return false
		}
	}
	return true
}

// PolynomialFit fits the trend of a time series: Polyfit with x the times
// 1, 2, ..., len(y), with the same refusals and coefficients.
func PolynomialFit(y []float64, deg int) ([]float64, error) {
	return Polyfit(matrix.Linspace(1, float64(len(y)), len(y)).ToSlice(), y, deg)
}

// Polyval returns the polynomial p, highest power first, evaluated at each
// x by Horner's rule, as numpy.polyval; an empty p gives zeros.
func Polyval(p, x []float64) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		for _, c := range p {
			out[i] = out[i]*v + c
		}
	}
	return out
}

// singularValues returns the singular values of the matrix given column by
// column, by one-sided Jacobi rotations on a copy.
func singularValues(cols [][]float64) []float64 {
	a := make([][]float64, len(cols))
	for j := range cols {
		a[j] = append([]float64(nil), cols[j]...)
	}
	for sweep := 0; sweep < 60 && jacobiSweep(a); sweep++ {
	}
	s := make([]float64, len(a))
	for j := range a {
		s[j] = math.Sqrt(dot(a[j], a[j]))
	}
	return s
}

// jacobiSweep makes every pair of columns orthogonal once and reports
// whether any pair needed a rotation.
func jacobiSweep(a [][]float64) bool {
	rotated := false
	for p := range a {
		for q := p + 1; q < len(a); q++ {
			rotated = rotatePair(a[p], a[q]) || rotated
		}
	}
	return rotated
}

// rotatePair rotates columns u and v so they become orthogonal, unless they
// already are to working precision.
func rotatePair(u, v []float64) bool {
	alpha, beta, gamma := dot(u, u), dot(v, v), dot(u, v)
	if gamma == 0 || math.Abs(gamma) <= 0x1p-52*math.Sqrt(alpha*beta) {
		return false
	}
	zeta := (beta - alpha) / (2 * gamma)
	t := math.Copysign(1, zeta) / (math.Abs(zeta) + math.Sqrt(1+zeta*zeta))
	c := 1 / math.Sqrt(1+t*t)
	s := c * t
	for i := range u {
		u[i], v[i] = c*u[i]-s*v[i], s*u[i]+c*v[i]
	}
	return true
}

// leastSquares returns c minimising |A·c - y| for A of full column rank,
// given column by column, by Householder QR; A and y are overwritten.
func leastSquares(cols [][]float64, y []float64) []float64 {
	for j := range cols {
		reflect(cols, y, j)
	}
	c := make([]float64, len(cols))
	for i := len(cols) - 1; i >= 0; i-- {
		s := y[i]
		for j := i + 1; j < len(cols); j++ {
			s -= cols[j][i] * c[j]
		}
		c[i] = s / cols[i][i]
	}
	return c
}

// reflect applies the Householder reflection that zeroes column j below
// row j to columns j onwards and to y.
func reflect(cols [][]float64, y []float64, j int) {
	x := cols[j][j:]
	norm := math.Sqrt(dot(x, x))
	if norm == 0 {
		return
	}
	v := append([]float64(nil), x...)
	v[0] += math.Copysign(norm, x[0])
	vv := dot(v, v)
	for k := j; k < len(cols); k++ {
		applyReflection(v, vv, cols[k][j:])
	}
	applyReflection(v, vv, y[j:])
}

// applyReflection replaces w by (I - 2·v·vᵀ/vv)·w.
func applyReflection(v []float64, vv float64, w []float64) {
	f := 2 * dot(v, w) / vv
	for i := range w {
		w[i] -= f * v[i]
	}
}

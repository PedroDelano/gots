package matrix

import (
	"fmt"
	"math"
)

// reducer reduces n values, read as at(0) .. at(n-1) in that order.
type reducer func(n int, at func(t int) float64) (float64, error)

// sumOf adds the values left to right; the sum of nothing is 0.
func sumOf(n int, at func(t int) float64) (float64, error) {
	s := 0.0
	for t := range n {
		s += at(t)
	}
	return s, nil
}

// meanOf is the sum divided by the count; the mean of nothing is NaN.
func meanOf(n int, at func(t int) float64) (float64, error) {
	s, _ := sumOf(n, at)
	return s / float64(n), nil
}

func minOf(n int, at func(t int) float64) (float64, error) {
	return extremeOf(n, at, "minimum", func(v, acc float64) bool { return v < acc })
}

func maxOf(n int, at func(t int) float64) (float64, error) {
	return extremeOf(n, at, "maximum", func(v, acc float64) bool { return v > acc })
}

// extremeOf keeps the value that is better than all before it; nothing is
// refused, and a NaN wins over every value.
func extremeOf(n int, at func(t int) float64, name string, better func(v, acc float64) bool) (float64, error) {
	if n == 0 {
		return 0, fmt.Errorf("matrix: zero-size array to reduction operation %s which has no identity", name)
	}
	acc := at(0)
	for t := 1; t < n; t++ {
		acc = pick(acc, at(t), better)
	}
	return acc, nil
}

func pick(acc, v float64, better func(v, acc float64) bool) float64 {
	if math.IsNaN(acc) {
		return acc
	}
	if math.IsNaN(v) || better(v, acc) {
		return v
	}
	return acc
}

func (m Matrix) whole(k reducer) (float64, error) {
	return k(len(m.data), func(t int) float64 { return m.data[t] })
}

// Sum returns the sum of all values, row-major; 0 when there are none.
func (m Matrix) Sum() float64 { s, _ := m.whole(sumOf); return s }

// Mean returns the mean of all values; NaN when there are none.
func (m Matrix) Mean() float64 { s, _ := m.whole(meanOf); return s }

// Min returns the smallest value; a matrix with no values is refused.
func (m Matrix) Min() (float64, error) { return m.whole(minOf) }

// Max returns the largest value; a matrix with no values is refused.
func (m Matrix) Max() (float64, error) { return m.whole(maxOf) }

// alongAxis reduces each column (axis 0, giving 1 x c) or each row (axis 1,
// giving r x 1); -2 means 0 and -1 means 1.
func (m Matrix) alongAxis(k reducer, axis int) (Matrix, error) {
	switch axis {
	case 0, -2:
		return m.reduceLines(k, 1, m.ncol, m.nrow, func(line, t int) int { return t*m.ncol + line })
	case 1, -1:
		return m.reduceLines(k, m.nrow, 1, m.ncol, func(line, t int) int { return line*m.ncol + t })
	}
	return Matrix{}, fmt.Errorf("matrix: axis %d is out of bounds for array of dimension 2", axis)
}

// reduceLines makes an r x c result, one value per line, each line being
// the n values at pos(line, 0) .. pos(line, n-1). A reduction that refuses
// nothing is refused whenever the lines are empty, even with no lines.
func (m Matrix) reduceLines(k reducer, r, c, n int, pos func(line, t int) int) (Matrix, error) {
	if _, err := k(0, nil); n == 0 && err != nil {
		return Matrix{}, err
	}
	out := Matrix{nrow: r, ncol: c, data: make([]float64, r*c)}
	for line := range out.data {
		out.data[line], _ = k(n, func(t int) float64 { return m.data[pos(line, t)] })
	}
	return out, nil
}

// SumAxis returns the sums along axis, as np.sum(keepdims=True).
func (m Matrix) SumAxis(axis int) (Matrix, error) { return m.alongAxis(sumOf, axis) }

// MeanAxis returns the means along axis, as np.mean(keepdims=True).
func (m Matrix) MeanAxis(axis int) (Matrix, error) { return m.alongAxis(meanOf, axis) }

// MinAxis returns the minima along axis; a reduced axis of length 0 is refused.
func (m Matrix) MinAxis(axis int) (Matrix, error) { return m.alongAxis(minOf, axis) }

// MaxAxis returns the maxima along axis; a reduced axis of length 0 is refused.
func (m Matrix) MaxAxis(axis int) (Matrix, error) { return m.alongAxis(maxOf, axis) }

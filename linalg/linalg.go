// Package linalg inverts square matrices, solves linear systems and
// computes determinants, as numpy.linalg does, by LU factorisation with
// partial pivoting.
package linalg

import (
	"errors"

	"example.com/matrix"
)

var (
	errNotSquare = errors.New("linalg: last 2 dimensions of the array must be square")
	errRows      = errors.New("linalg: b must have as many rows as a")
	errSingular  = errors.New("linalg: singular matrix")
)

// square factorises a when it is square.
func square(a matrix.Matrix) (lu, error) {
	r, c := a.Shape()
	if r != c {
		return lu{}, errNotSquare
	}
	return factor(a.ToSlice(), r), nil
}

// Inv returns the inverse of a, as numpy.linalg.inv. A matrix that is not
// square, or is singular, is refused. The inverse of 0 x 0 is 0 x 0.
func Inv(a matrix.Matrix) (matrix.Matrix, error) {
	r, _ := a.Shape()
	return Solve(a, matrix.Identity(r))
}

// Solve returns x with a·x = b, as numpy.linalg.solve. Refused, in this
// order: a not square; b's rows differ from a's; a singular.
func Solve(a, b matrix.Matrix) (matrix.Matrix, error) {
	d, err := square(a)
	if err != nil {
		return matrix.Matrix{}, err
	}
	br, bc := b.Shape()
	if br != d.n {
		return matrix.Matrix{}, errRows
	}
	if d.singular {
		return matrix.Matrix{}, errSingular
	}
	return fromFlat(d.n, bc, d.solve(b.ToSlice(), bc)), nil
}

// fromFlat builds an r x c matrix from row-major values.
func fromFlat(r, c int, v []float64) matrix.Matrix {
	m := matrix.Zeros(r, c)
	for i := range r {
		for j := range c {
			m.Set(i, j, v[i*c+j])
		}
	}
	return m
}

// Det returns the determinant of a, as numpy.linalg.det: 0 for a singular
// matrix and 1 for 0 x 0. A matrix that is not square is refused.
func Det(a matrix.Matrix) (float64, error) {
	d, err := square(a)
	if err != nil {
		return 0, err
	}
	return d.det(), nil
}

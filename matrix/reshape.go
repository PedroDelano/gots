package matrix

import (
	"errors"
	"fmt"
)

// reshapeDims works out the target shape of a reshape of size values into
// r x c, inferring a -1 from the other size when that size is positive and
// divides size.
func reshapeDims(size, r, c int) (int, int, error) {
	if r == -1 && c == -1 {
		return 0, 0, errors.New("matrix: can only specify one unknown dimension")
	}
	if gr, gc := infer(size, r, c); fits(size, gr, gc) {
		return gr, gc, nil
	}
	return 0, 0, fmt.Errorf("matrix: cannot reshape array of size %d into shape (%d, %d)", size, r, c)
}

// infer replaces a -1 size by the one that fits, or by -1 when none does.
func infer(size, r, c int) (int, int) {
	if r == -1 {
		return inferred(size, c), c
	}
	if c == -1 {
		return r, inferred(size, r)
	}
	return r, c
}

// fits is whether an r x c shape holds exactly size values.
func fits(size, r, c int) bool { return r >= 0 && c >= 0 && r*c == size }

// inferred is size / other when other is positive and divides size, else -1.
func inferred(size, other int) int {
	if other <= 0 || size%other != 0 {
		return -1
	}
	return size / other
}

// Reshape returns a copy of m with the same row-major values under the
// shape r x c, as np.reshape; one of r, c may be -1 and is then inferred.
func (m Matrix) Reshape(r, c int) (Matrix, error) {
	r, c, err := reshapeDims(len(m.data), r, c)
	if err != nil {
		return Matrix{}, err
	}
	return Matrix{nrow: r, ncol: c, data: m.ToSlice()}, nil
}

// Flatten returns a copy of m's values as one row, as ndarray.flatten.
func (m Matrix) Flatten() Matrix {
	return Matrix{nrow: 1, ncol: len(m.data), data: m.ToSlice()}
}

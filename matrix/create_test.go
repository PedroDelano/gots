package matrix

import (
	"math"
	"reflect"
	"testing"
)

// The expected values below were worked out by hand from NumPy's documented
// rules (the machine that wrote them had no NumPy); each names the NumPy
// expression it stands for.

func mustArray(t *testing.T, rows [][]float64) Matrix {
	t.Helper()
	m, err := Array(rows)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func sameValues(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !sameValue(a[i], b[i]) {
			return false
		}
	}
	return true
}

// sameValue is equality with NaN equal to NaN.
func sameValue(a, b float64) bool { return a == b || math.IsNaN(a) && math.IsNaN(b) }

func expectValue(t *testing.T, got, want float64) {
	t.Helper()
	if !sameValue(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func expectRows(t *testing.T, m Matrix, r, c int, want []float64) {
	t.Helper()
	if gr, gc := m.Shape(); gr != r || gc != c || !sameValues(m.ToSlice(), want) {
		t.Fatalf("got %dx%d %v, want %dx%d %v", gr, gc, m.ToSlice(), r, c, want)
	}
}

func expectPanic(t *testing.T, msg string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != msg {
			t.Fatalf("panic %v, want %q", got, msg)
		}
	}()
	f()
}

func expectErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg {
		t.Fatalf("error %v, want %q", err, msg)
	}
}

func TestArray(t *testing.T) {
	rows := [][]float64{{1, 2, 3}, {4, 5, 6}}
	m := mustArray(t, rows) // np.array([[1,2,3],[4,5,6]])
	expectRows(t, m, 2, 3, []float64{1, 2, 3, 4, 5, 6})
	if m.At(-1, -1) != 6 {
		t.Fatal("At(-1,-1) != 6")
	}
	rows[0][0] = 99
	if m.At(0, 0) != 1 {
		t.Fatal("matrix shares storage with its rows")
	}
	_, err := Array([][]float64{{1, 2}, {3}})
	expectErr(t, err, "matrix: inhomogeneous shape: row 1 has 1 values, row 0 has 2")
	_, err = Array([][]float64{{1, 2}, {3, 4}, {5}, {6, 7, 8}})
	expectErr(t, err, "matrix: inhomogeneous shape: row 2 has 1 values, row 0 has 2")
	expectRows(t, mustArray(t, nil), 0, 0, nil)                             // np.array([]).reshape(0, 0)
	expectRows(t, mustArray(t, [][]float64{{}, {}, {}}), 3, 0, []float64{}) // np.array([[],[],[]])
}

func TestFilled(t *testing.T) {
	expectRows(t, Zeros(2, 2), 2, 2, []float64{0, 0, 0, 0})   // np.zeros((2,2))
	expectRows(t, Ones(1, 3), 1, 3, []float64{1, 1, 1})       // np.ones((1,3))
	expectRows(t, Full(2, 1, 0.3), 2, 1, []float64{0.3, 0.3}) // np.full((2,1), 0.3)
	expectRows(t, Identity(2), 2, 2, []float64{1, 0, 0, 1})   // np.identity(2)
	expectRows(t, Eye(2, 3, 1), 2, 3, []float64{0, 1, 0, 0, 0, 1})
	expectRows(t, Eye(3, 2, -1), 3, 2, []float64{0, 0, 1, 0, 0, 1})
	expectRows(t, Zeros(0, 3), 0, 3, []float64{})
}

func TestRanges(t *testing.T) {
	expectRows(t, Arange(0, 1, 0.25), 1, 4, []float64{0, 0.25, 0.5, 0.75})
	expectRows(t, Arange(5, 0, -2), 1, 3, []float64{5, 3, 1})
	expectRows(t, Arange(2, 2, 1), 1, 0, []float64{})
	expectRows(t, Arange(0.1, 0.45, 0.1), 1, 4, []float64{0.1, 0.2, 0.30000000000000004, 0.4}) // np.arange(0.1, 0.45, 0.1)
	expectRows(t, Linspace(0, 1, 5), 1, 5, []float64{0, 0.25, 0.5, 0.75, 1})
	expectRows(t, Linspace(2, 3, 1), 1, 1, []float64{2})
	expectRows(t, Linspace(2, 3, 0), 1, 0, []float64{})
	if Linspace(0, 0.3, 4).At(0, -1) != 0.3 {
		t.Fatal("last value is not exactly stop")
	}
}

func TestNegativeArgumentsPanic(t *testing.T) {
	neg := "matrix: negative dimensions are not allowed"
	expectPanic(t, neg, func() { Zeros(-1, 2) })
	expectPanic(t, neg, func() { Ones(2, -1) })
	expectPanic(t, neg, func() { Full(-1, -1, 0) })
	expectPanic(t, neg, func() { Identity(-1) })
	expectPanic(t, neg, func() { Eye(1, -2, 0) })
	expectPanic(t, "matrix: arange step must not be zero", func() { Arange(0, 1, 0) })
	expectPanic(t, "matrix: number of samples, -1, must be non-negative", func() { Linspace(0, 1, -1) })
}

func TestNewStorage(t *testing.T) {
	for _, m := range []Matrix{Zeros(2, 3), Eye(2, 3, 0), Arange(0, 3, 1), Linspace(0, 1, 3)} {
		if r, c := m.Shape(); len(m.data) != r*c || !reflect.DeepEqual(m.ToSlice(), m.data) {
			t.Fatal("bad storage")
		}
	}
}

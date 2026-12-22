package linalg

import (
	"math"
	"slices"
	"testing"

	"example.com/matrix"
)

// The machine that wrote these tests had no NumPy: the expected values of
// the 5 x 5 system were computed exactly in rational arithmetic (Python's
// fractions) and rounded to float64, which is what numpy.linalg returns to
// within the tolerance used.

func arr(t *testing.T, rows [][]float64) matrix.Matrix {
	t.Helper()
	m, err := matrix.Array(rows)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func near(t *testing.T, got matrix.Matrix, want [][]float64, tol float64) {
	t.Helper()
	g := got.ToRows()
	if len(g) != len(want) {
		t.Fatalf("got %v, want %v", g, want)
	}
	for i := range want {
		if !rowNear(g[i], want[i], tol) {
			t.Fatalf("got %v, want %v", g, want)
		}
	}
}

// rowNear compares within tol, relative above 1 and absolute below.
func rowNear(g, w []float64, tol float64) bool {
	if len(g) != len(w) {
		return false
	}
	for j := range w {
		if math.Abs(g[j]-w[j]) > tol*max(1, math.Abs(w[j])) {
			return false
		}
	}
	return true
}

func expectDet(t *testing.T, a matrix.Matrix, want, tol float64) {
	t.Helper()
	if got, err := Det(a); err != nil || math.Abs(got-want) > tol {
		t.Fatalf("Det = %v, %v; want %v", got, err, want)
	}
}

func expectErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg {
		t.Fatalf("error %v, want %q", err, msg)
	}
}

func TestTwoByTwo(t *testing.T) {
	a := arr(t, [][]float64{{4, 7}, {2, 6}})
	inv, err := Inv(a) // np.linalg.inv([[4,7],[2,6]])
	if err != nil {
		t.Fatal(err)
	}
	near(t, inv, [][]float64{{0.6, -0.7}, {-0.2, 0.4}}, 1e-15)
	expectDet(t, a, 10, 1e-14) // np.linalg.det([[4,7],[2,6]])
	x, _ := Solve(arr(t, [][]float64{{3, 1}, {1, 2}}), arr(t, [][]float64{{9}, {8}}))
	near(t, x, [][]float64{{2}, {3}}, 1e-15)
	near(t, a, [][]float64{{4, 7}, {2, 6}}, 0)
}

func TestSingularAndEmpty(t *testing.T) {
	s := arr(t, [][]float64{{1, 2}, {2, 4}})
	_, err := Inv(s)
	expectErr(t, err, "linalg: singular matrix")
	expectDet(t, s, 0, 0)
	e := matrix.Zeros(0, 0)
	expectDet(t, e, 1, 0)
	inv, err := Inv(e)
	if r, c := inv.Shape(); err != nil || r+c != 0 {
		t.Fatal(err)
	}
	s.Set(1, 1, 5)
	if _, err := Inv(s); err != nil {
		t.Fatal("singularity must follow the values")
	}
}

func TestRefusals(t *testing.T) {
	sq := "linalg: last 2 dimensions of the array must be square"
	r := matrix.Ones(2, 3)
	_, err := Inv(r)
	expectErr(t, err, sq)
	_, err = Det(r)
	expectErr(t, err, sq)
	_, err = Solve(r, matrix.Ones(5, 1))
	expectErr(t, err, sq)
	_, err = Solve(matrix.Ones(2, 2), matrix.Ones(3, 1))
	expectErr(t, err, "linalg: b must have as many rows as a")
	_, err = Solve(matrix.Ones(2, 2), matrix.Ones(2, 1))
	expectErr(t, err, "linalg: singular matrix")
}

var a5 = [][]float64{
	{0.726, 0.676, -0.11, 0.465, 0.477},
	{-0.705, 0.583, 0.461, -0.768, -0.644},
	{-0.547, -0.889, -0.972, -0.686, -0.563},
	{-0.441, -0.957, 0.816, 0.295, 0.173},
	{0.575, 0.187, -0.22, 0.426, -0.872},
}

func TestFiveByFive(t *testing.T) {
	a := arr(t, a5)  // condition number about 850
	inv, _ := Inv(a) // np.linalg.inv(a5)
	near(t, inv, [][]float64{
		{-93.52995943520283, -36.573618345227835, -45.32189277659588, -47.07244770096335, -4.22900029278463},
		{34.9989264688039, 13.847027847792472, 16.554800009662646, 17.04957019333862, 1.6126436119823633},
		{-41.25323978813984, -15.653493830550834, -20.30208762343104, -20.188610271811008, -1.9030958682334798},
		{88.21888265842851, 33.91463174103035, 42.40234383104121, 44.49763766999306, 4.661646705136996},
		{-0.6628103895573126, -0.6296268079916292, -0.4982603160061158, -0.5514907049130011, -0.8320736531086409},
	}, 1e-10)
	expectDet(t, a, 0.024716472282430076, 1e-10) // np.linalg.det(a5)
	b := arr(t, [][]float64{{-0.075}, {0.437}, {-0.886}, {0.747}, {0.59}})
	x, _ := Solve(a, b) // np.linalg.solve(a5, b)
	near(t, x, [][]float64{{-6.470955864522956}, {2.4461675412574544}, {-1.9626526207809027}, {6.625908132661259}, {-0.6868645077982348}}, 1e-10)
	if !slices.Equal(a.ToSlice(), arr(t, a5).ToSlice()) || b.At(0, 0) != -0.075 {
		t.Fatal("operands changed")
	}
}

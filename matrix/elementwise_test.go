package matrix

import (
	"math"
	"testing"
)

func TestBroadcast(t *testing.T) {
	a := mustArray(t, [][]float64{{1, 2, 3}, {4, 5, 6}})
	got, _ := Add(a, mustArray(t, [][]float64{{10, 20, 30}}))
	expectRows(t, got, 2, 3, []float64{11, 22, 33, 14, 25, 36})
	got, _ = Add(a, mustArray(t, [][]float64{{100}, {200}}))
	expectRows(t, got, 2, 3, []float64{101, 102, 103, 204, 205, 206})
	got, err := Add(a, Zeros(2, 2))
	expectErr(t, err, "matrix: operands could not be broadcast together with shapes (2, 3) (2, 2)")
	expectRows(t, got, 0, 0, nil)
	got, _ = Add(Zeros(0, 3), Ones(1, 3))
	expectRows(t, got, 0, 3, []float64{})
	expectRows(t, a, 2, 3, []float64{1, 2, 3, 4, 5, 6})
}

func TestOperations(t *testing.T) {
	a := mustArray(t, [][]float64{{1.5, -2.25}})
	b := mustArray(t, [][]float64{{0.5}})
	got, _ := Sub(a, b) // np.array([[1.5,-2.25]]) - np.array([[0.5]])
	expectRows(t, got, 1, 2, []float64{1, -2.75})
	got, _ = Mul(a, b)
	expectRows(t, got, 1, 2, []float64{0.75, -1.125})
	got, _ = Div(b, a)
	expectRows(t, got, 1, 2, []float64{0.5 / 1.5, 0.5 / -2.25})
	expectRows(t, a, 1, 2, []float64{1.5, -2.25})
	expectRows(t, b, 1, 1, []float64{0.5})
}

func TestNumberForms(t *testing.T) {
	a := mustArray(t, [][]float64{{1, -1, 0}})
	expectRows(t, a.DivScalar(0), 1, 3, []float64{math.Inf(1), math.Inf(-1), math.NaN()})
	expectRows(t, a.AddScalar(0.5), 1, 3, []float64{1.5, -0.5, 0.5})
	expectRows(t, a.SubScalar(2), 1, 3, []float64{-1, -3, -2})
	expectRows(t, a.MulScalar(-3), 1, 3, []float64{-3, 3, 0})
	expectRows(t, Zeros(0, 3).AddScalar(1), 0, 3, []float64{})
	expectRows(t, a, 1, 3, []float64{1, -1, 0})
}

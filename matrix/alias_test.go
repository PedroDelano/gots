package matrix

import (
	"slices"
	"testing"
)

func TestProductAliases(t *testing.T) {
	a := mustArray(t, [][]float64{{1, 2}, {3, 4}, {5, 6}})
	b := mustArray(t, [][]float64{{0.5, -1}, {2, 0.25}})
	want, _ := a.MatrixMult(b)
	for _, f := range []func(Matrix, Matrix) (Matrix, error){Dot, Matmul} {
		got, err := f(a, b)
		if err != nil || !slices.Equal(got.ToSlice(), want.ToSlice()) {
			t.Fatal("product differs")
		}
		_, err = f(b, a)
		_, werr := b.MatrixMult(a)
		expectErr(t, err, werr.Error())
	}
	expectRows(t, a.T(), 2, 3, []float64{1, 3, 5, 2, 4, 6})
	expectRows(t, a, 3, 2, []float64{1, 2, 3, 4, 5, 6})
}

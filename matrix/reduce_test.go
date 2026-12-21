package matrix

import (
	"math"
	"testing"
)

func TestAxisReductions(t *testing.T) {
	a := mustArray(t, [][]float64{{1, 2, 3}, {4, 5, 6}})
	for _, ax := range []int{0, -2} {
		got, _ := a.SumAxis(ax) // np.sum(a, axis=0, keepdims=True)
		expectRows(t, got, 1, 3, []float64{5, 7, 9})
	}
	for _, ax := range []int{1, -1} {
		got, _ := a.SumAxis(ax)
		expectRows(t, got, 2, 1, []float64{6, 15})
	}
	got, _ := a.MinAxis(-1)
	expectRows(t, got, 2, 1, []float64{1, 4})
	got, _ = a.MaxAxis(0)
	expectRows(t, got, 1, 3, []float64{4, 5, 6})
	got, _ = a.MeanAxis(1)
	expectRows(t, got, 2, 1, []float64{2, 5})
	_, err := a.MaxAxis(2)
	expectErr(t, err, "matrix: axis 2 is out of bounds for array of dimension 2")
	_, err = a.SumAxis(-3)
	expectErr(t, err, "matrix: axis -3 is out of bounds for array of dimension 2")
	expectRows(t, a, 2, 3, []float64{1, 2, 3, 4, 5, 6})
}

func TestAxesOfLengthZero(t *testing.T) {
	got, _ := Zeros(3, 0).MinAxis(0)
	expectRows(t, got, 1, 0, []float64{})
	_, err := Zeros(0, 3).MinAxis(0)
	expectErr(t, err, "matrix: zero-size array to reduction operation minimum which has no identity")
	_, err = Zeros(0, 0).MaxAxis(1)
	expectErr(t, err, "matrix: zero-size array to reduction operation maximum which has no identity")
	got, _ = Zeros(0, 3).SumAxis(0)
	expectRows(t, got, 1, 3, []float64{0, 0, 0})
	got, _ = Zeros(0, 3).MeanAxis(0)
	expectRows(t, got, 1, 3, []float64{math.NaN(), math.NaN(), math.NaN()})
}

func TestWholeReductions(t *testing.T) {
	a := mustArray(t, [][]float64{{1, 2, 3}, {4, 5, 6}})
	mn, _ := a.Min()
	mx, _ := a.Max()
	expectValue(t, a.Mean(), 3.5)
	expectValue(t, a.Sum(), 21)
	expectValue(t, mn, 1)
	expectValue(t, mx, 6)
	s := mustArray(t, [][]float64{{0.1, 0.2, 0.3}})
	if math.Abs(s.Mean()-0.2) > 1e-12*0.2 { // np.mean([0.1,0.2,0.3])
		t.Fatal("mean")
	}
}

func TestReductionsOfNothingAndNaN(t *testing.T) {
	e := Zeros(0, 3)
	_, err := e.Min()
	expectErr(t, err, "matrix: zero-size array to reduction operation minimum which has no identity")
	_, err = e.Max()
	expectErr(t, err, "matrix: zero-size array to reduction operation maximum which has no identity")
	expectValue(t, e.Sum(), 0)
	expectValue(t, e.Mean(), math.NaN())
	n := mustArray(t, [][]float64{{1, math.NaN(), -1}})
	mn, _ := n.Min()
	mx, _ := n.Max()
	expectValue(t, mn, math.NaN())
	expectValue(t, mx, math.NaN())
	expectValue(t, n.Sum(), math.NaN())
}

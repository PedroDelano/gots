package matrix

import (
	"slices"
	"testing"
)

func TestAtAndSet(t *testing.T) {
	m := mustArray(t, [][]float64{{1, 2, 3}, {4, 5, 6}})
	if m.At(-2, -3) != 1 || m.At(1, 2) != 6 || m.At(-1, 0) != 4 {
		t.Fatal("At")
	}
	expectPanic(t, "matrix: index 2 is out of bounds for axis 0 with size 2", func() { m.At(2, 0) })
	expectPanic(t, "matrix: index -3 is out of bounds for axis 0 with size 2", func() { m.At(-3, 0) })
	expectPanic(t, "matrix: index 3 is out of bounds for axis 1 with size 3", func() { m.At(0, 3) })
	expectPanic(t, "matrix: index -4 is out of bounds for axis 1 with size 3", func() { m.Set(0, -4, 1) })
	expectPanic(t, "matrix: index 5 is out of bounds for axis 0 with size 2", func() { m.Set(5, 9, 1) })
	m.Set(-1, 1, 0.5)
	expectRows(t, m, 2, 3, []float64{1, 2, 3, 4, 0.5, 6})
}

func TestReadBackCopies(t *testing.T) {
	m := mustArray(t, [][]float64{{1, 2}, {3, 4}})
	s := m.ToSlice()
	rows := m.ToRows()
	if !slices.Equal(s, []float64{1, 2, 3, 4}) || !slices.Equal(rows[1], []float64{3, 4}) {
		t.Fatal("values")
	}
	s[0], rows[0][0] = 9, 9
	rows[0] = append(rows[0], 7)
	expectRows(t, m, 2, 2, []float64{1, 2, 3, 4})
	expectValue(t, rows[1][0], 3)
}

package matrix

import "testing"

func TestReshape(t *testing.T) {
	m := mustArray(t, [][]float64{{1, 2, 3}, {4, 5, 6}})
	want := []float64{1, 2, 3, 4, 5, 6}
	for _, rc := range [][2]int{{3, -1}, {-1, 2}, {3, 2}} {
		got, err := m.Reshape(rc[0], rc[1]) // np.reshape(m, (3, -1)) etc.
		if err != nil {
			t.Fatal(err)
		}
		expectRows(t, got, 3, 2, want)
	}
	_, err := m.Reshape(4, 2)
	expectErr(t, err, "matrix: cannot reshape array of size 6 into shape (4, 2)")
	_, err = m.Reshape(-1, -1)
	expectErr(t, err, "matrix: can only specify one unknown dimension")
	_, err = m.Reshape(-1, 4)
	expectErr(t, err, "matrix: cannot reshape array of size 6 into shape (-1, 4)")
	_, err = m.Reshape(-2, -3)
	expectErr(t, err, "matrix: cannot reshape array of size 6 into shape (-2, -3)")
	_, err = m.Reshape(0, -1)
	expectErr(t, err, "matrix: cannot reshape array of size 6 into shape (0, -1)")
	expectRows(t, m.Flatten(), 1, 6, want)
	expectRows(t, m, 2, 3, want)
}

func TestReshapeOfNothing(t *testing.T) {
	e := Zeros(0, 3)
	_, err := e.Reshape(0, -1)
	expectErr(t, err, "matrix: cannot reshape array of size 0 into shape (0, -1)")
	_, err = e.Reshape(-1, 0)
	expectErr(t, err, "matrix: cannot reshape array of size 0 into shape (-1, 0)")
	got, _ := e.Reshape(-1, 3)
	expectRows(t, got, 0, 3, []float64{})
	got, _ = e.Reshape(3, -1)
	expectRows(t, got, 3, 0, []float64{})
}

func TestReshapeCopies(t *testing.T) {
	m := mustArray(t, [][]float64{{1, 2}})
	r, _ := m.Reshape(2, 1)
	f := m.Flatten()
	r.Set(0, 0, 9)
	f.Set(0, 1, 9)
	expectRows(t, m, 1, 2, []float64{1, 2})
}

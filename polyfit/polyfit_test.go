package polyfit

import (
	"math"
	"slices"
	"testing"
)

// The machine that wrote these tests had no NumPy: the expected coefficients
// of the degree-5 fit are the exact least-squares solution, computed in
// rational arithmetic (Python's fractions) and rounded to float64, which is
// what numpy.polyfit returns to within the tolerance used.

// close compares within tol relative, or tol absolute for values below 1;
// floor 0 makes the comparison purely relative.
func close(t *testing.T, got, want []float64, tol, floor float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > tol*max(math.Abs(want[i]), floor) {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func fit(t *testing.T, x, y []float64, deg int) []float64 {
	t.Helper()
	p, err := Polyfit(x, y, deg)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFits(t *testing.T) {
	close(t, fit(t, []float64{0, 1, 2, 3}, []float64{1, 3, 5, 7}, 1), []float64{2, 1}, 1e-12, 1)
	close(t, fit(t, []float64{1, 2, 3}, []float64{1, 4, 9}, 2), []float64{1, 0, 0}, 1e-12, 1)
	close(t, fit(t, []float64{1, 2, 3}, []float64{5, 5, 5}, 0), []float64{5}, 1e-12, 1)
	p, err := PolynomialFit([]float64{2, 4, 6, 8}, 1)
	if err != nil {
		t.Fatal(err)
	}
	close(t, p, []float64{2, 0}, 1e-12, 1)
}

func TestRefusals(t *testing.T) {
	cases := []struct {
		x, y []float64
		deg  int
		msg  string
	}{
		{[]float64{1, 1, 1}, []float64{1, 2, 3}, 1, "polyfit: the x values cannot determine 2 coefficients"},
		{[]float64{1, 2, 3}, []float64{1, 2, 3}, 3, "polyfit: the x values cannot determine 4 coefficients"},
		{[]float64{1, 2}, []float64{1, 2}, -1, "polyfit: expected deg >= 0"},
		{nil, nil, 0, "polyfit: expected non-empty vector for x"},
		{[]float64{1, 2, 3}, []float64{1, 2}, 0, "polyfit: expected x and y to have same length"},
		{nil, []float64{1}, -2, "polyfit: expected deg >= 0"},
		{[]float64{1, 1, 1}, []float64{1}, 5, "polyfit: expected x and y to have same length"},
		{[]float64{0, 1e-300, 2e-300}, []float64{1, 2, 3}, 2, "polyfit: the x values cannot determine 3 coefficients"},
	}
	for _, c := range cases {
		p, err := Polyfit(c.x, c.y, c.deg)
		expectRefused(t, p, err, c.msg)
	}
	p, err := PolynomialFit([]float64{1, 2}, 2)
	expectRefused(t, p, err, "polyfit: the x values cannot determine 3 coefficients")
}

func expectRefused(t *testing.T, p []float64, err error, msg string) {
	t.Helper()
	if err == nil || err.Error() != msg || p != nil {
		t.Fatalf("got %v, %v; want %q", p, err, msg)
	}
}

func TestPolyval(t *testing.T) {
	x := []float64{0, 1, 2, 3}
	if !slices.Equal(Polyval([]float64{1, 0, -1}, x), []float64{-1, 0, 3, 8}) {
		t.Fatal("polyval")
	}
	if !slices.Equal(Polyval(nil, x), []float64{0, 0, 0, 0}) {
		t.Fatal("empty p")
	}
	close(t, Polyval([]float64{0.5, -1.25}, []float64{0.1}), []float64{0.05 - 1.25}, 1e-15, 1) // np.polyval([0.5,-1.25],[0.1])
}

var noisy = []float64{2.327313, 2.673575, 2.800533, 2.935917, 2.972623, 3.104846, 3.266899, 3.201583, 3.243637, 3.12489, 3.079428, 2.977765, 2.689587, 2.813749, 2.622513, 2.432858, 1.987621, 1.713579, 1.482037, 1.153181, 0.799546, 0.267441, -0.24466, -1.007199, -1.641005, -2.448809, -3.462307, -4.227479, -5.44429, -6.580299, -8.061982, -9.47312, -10.930112, -12.496818, -14.102417, -15.902581, -17.807878, -19.758123, -21.66496, -23.477908, -25.687694, -27.589892, -29.558005, -31.69035, -33.404528, -35.044, -37.005529, -38.293791, -39.518465, -40.581726}

func TestDegreeFiveOnFiftyPoints(t *testing.T) {
	y := slices.Clone(noisy)
	p, err := PolynomialFit(y, 5) // np.polyfit(np.arange(1, 51), noisy, 5)
	if err != nil {
		t.Fatal(err)
	}
	close(t, p, []float64{1.0320030216496045e-06, -0.00010426189393722939, 0.0032005665483982476, -0.053963375386328546, 0.4296762668510152, 1.9454014908920318}, 1e-8, 0)
	if !slices.Equal(y, noisy) {
		t.Fatal("y changed")
	}
}

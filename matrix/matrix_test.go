package matrix

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"runtime"
	"testing"
)

// refMatrix is the implementation as of commit 55f135f: one slice per row,
// i-j-k product. It is the reference for the tests and the benchmark baseline.
type refMatrix struct {
	nrow, ncol int
	data       [][]float64
}

func refNew(nrow, ncol int) refMatrix {
	m := refMatrix{nrow: nrow, ncol: ncol}
	m.Generate()
	return m
}

func (m *refMatrix) Generate() {
	m.data = make([][]float64, m.nrow)
	for i := range m.data {
		m.data[i] = make([]float64, m.ncol)
	}
}

func (m *refMatrix) ScalarMult(x float64) {
	for i := range m.nrow {
		for j := range m.ncol {
			m.data[i][j] = m.data[i][j] * x
		}
	}
}

func (m *refMatrix) ScalarSum(x float64) {
	for i := range m.nrow {
		for j := range m.ncol {
			m.data[i][j] = m.data[i][j] + x
		}
	}
}

func (m *refMatrix) Transpose() refMatrix {
	tm := refMatrix{nrow: m.ncol, ncol: m.nrow}
	tm.Generate()
	for i := range m.nrow {
		for j := range m.ncol {
			tm.data[j][i] = m.data[i][j]
		}
	}
	return tm
}

func (m1 *refMatrix) MatrixMult(m2 refMatrix) (refMatrix, error) {
	if m1.ncol != m2.nrow {
		return refMatrix{}, errors.New("matrix: can only multiply a matrix (m, n) by another (n, p)")
	}
	m3 := refNew(m1.nrow, m2.ncol)
	n := m1.ncol
	for i := range m1.nrow {
		for j := range m2.ncol {
			curr := 0.0
			for k := range n {
				curr += (m1.data[i][k] * m2.data[k][j])
			}
			m3.data[i][j] = curr
		}
	}
	return m3, nil
}

func (m refMatrix) Print() {
	for _, row := range m.data {
		fmt.Printf("[")
		for _, val := range row {
			fmt.Printf("%10.4f ", val)
		}
		fmt.Printf("]\n")
	}
	fmt.Println()
}

// pair builds the same r x c matrix in both implementations from gen(i, j).
func pair(r, c int, gen func(i, j int) float64) (Matrix, refMatrix) {
	m, ref := New(r, c), refNew(r, c)
	for i := range r {
		for j := range c {
			v := gen(i, j)
			m.data[i*c+j] = v
			ref.data[i][j] = v
		}
	}
	return m, ref
}

func intGen(seed int64) func(i, j int) float64 {
	rng := rand.New(rand.NewSource(seed))
	return func(i, j int) float64 { return float64(rng.Intn(21) - 10) }
}

func realGen(seed int64) func(i, j int) float64 {
	rng := rand.New(rand.NewSource(seed))
	return func(i, j int) float64 { return rng.NormFloat64() * 100 }
}

// same reports where m and ref differ by more than tol relative (0: exactly).
func same(t *testing.T, m Matrix, ref refMatrix, tol float64) {
	t.Helper()
	if m.nrow != ref.nrow || m.ncol != ref.ncol || len(m.data) != m.nrow*m.ncol {
		t.Fatalf("shape (%d, %d) len %d, want (%d, %d)", m.nrow, m.ncol, len(m.data), ref.nrow, ref.ncol)
	}
	for i := range ref.nrow {
		for j := range ref.ncol {
			got, want := m.data[i*m.ncol+j], ref.data[i][j]
			if math.Abs(got-want) > tol*math.Max(1, math.Abs(want)) {
				t.Fatalf("(%d, %d) = %v, want %v", i, j, got, want)
			}
		}
	}
}

func clone(m Matrix) Matrix {
	return Matrix{nrow: m.nrow, ncol: m.ncol, data: append([]float64(nil), m.data...)}
}

func unchanged(t *testing.T, before, after Matrix) {
	t.Helper()
	if before.nrow != after.nrow || before.ncol != after.ncol {
		t.Fatal("operand shape changed")
	}
	for i := range before.data {
		if before.data[i] != after.data[i] {
			t.Fatalf("operand value %d changed", i)
		}
	}
}

var shapes = [][2]int{{0, 0}, {0, 3}, {3, 0}, {1, 1}, {4, 3}, {67, 129}, {129, 31}}

func TestNew(t *testing.T) {
	for _, s := range shapes {
		m := New(s[0], s[1])
		same(t, m, refNew(s[0], s[1]), 0)
	}
}

// recovered runs f and returns the value it panicked with (nil if none).
func recovered(f func()) (v any) {
	defer func() { v = recover() }()
	f()
	return nil
}

func TestNewNegativePanics(t *testing.T) {
	const want = "runtime error: makeslice: len out of range"
	for _, s := range [][2]int{{-1, 2}, {2, -1}, {-2, -3}} {
		got := recovered(func() { New(s[0], s[1]) })
		ref := recovered(func() { refNew(s[0], s[1]) })
		err, ok := got.(runtime.Error)
		if !ok || err.Error() != want {
			t.Errorf("New(%d, %d) panicked with %v, want runtime error %q", s[0], s[1], got, want)
		}
		if got != ref {
			t.Errorf("New(%d, %d) panicked with %v, reference with %v", s[0], s[1], got, ref)
		}
	}
	if got := recovered(func() { New(0, -1) }); got == nil || got.(runtime.Error).Error() != want {
		t.Errorf("New(0, -1) panicked with %v, want runtime error %q", got, want)
	}
}

func TestGenerate(t *testing.T) {
	for _, s := range shapes {
		m, _ := pair(s[0], s[1], intGen(1))
		before := m.data
		m.Generate()
		same(t, m, refNew(s[0], s[1]), 0)
		if len(m.data) > 0 && &before[0] != &m.data[0] {
			t.Error("Generate reallocated existing storage")
		}
	}
	var empty Matrix
	empty.nrow, empty.ncol = 2, 3
	empty.Generate()
	same(t, empty, refNew(2, 3), 0)
}

func TestScalar(t *testing.T) {
	for _, s := range shapes {
		m, ref := pair(s[0], s[1], realGen(2))
		m.ScalarMult(-1.5)
		ref.ScalarMult(-1.5)
		m.ScalarSum(3.25)
		ref.ScalarSum(3.25)
		same(t, m, ref, 0)
	}
}

func TestTranspose(t *testing.T) {
	for _, s := range append(shapes, [2]int{513, 47}) {
		m, ref := pair(s[0], s[1], realGen(3))
		before := clone(m)
		same(t, m.Transpose(), ref.Transpose(), 0)
		unchanged(t, before, m)
	}
}

func TestMatrixMultMismatch(t *testing.T) {
	a, b := New(2, 3), New(2, 3)
	got, err := a.MatrixMult(b)
	if err == nil || err.Error() != "matrix: can only multiply a matrix (m, n) by another (n, p)" {
		t.Fatalf("err = %v", err)
	}
	if got.nrow != 0 || got.ncol != 0 || got.data != nil {
		t.Fatalf("result %+v, want Matrix{}", got)
	}
}

var products = [][3]int{{0, 0, 0}, {0, 3, 2}, {3, 0, 2}, {2, 3, 0}, {1, 1, 1}, {4, 3, 4},
	{67, 129, 31}, {131, 257, 129}, {300, 200, 150}}

func checkProducts(t *testing.T, gen func(int64) func(i, j int) float64, tol float64) {
	t.Helper()
	for n, s := range products {
		a, ra := pair(s[0], s[1], gen(int64(10+n)))
		b, rb := pair(s[1], s[2], gen(int64(50+n)))
		ca, cb := clone(a), clone(b)
		got, err := a.MatrixMult(b)
		want, _ := ra.MatrixMult(rb)
		if err != nil {
			t.Fatal(err)
		}
		same(t, got, want, tol)
		unchanged(t, ca, a)
		unchanged(t, cb, b)
	}
}

func TestMatrixMultExactOnIntegers(t *testing.T) { checkProducts(t, intGen, 0) }

func TestMatrixMultRandomReals(t *testing.T) { checkProducts(t, realGen, 1e-12) }

func TestMatrixMultSameOnAnyGOMAXPROCS(t *testing.T) {
	a, _ := pair(300, 200, realGen(7))
	b, _ := pair(200, 150, realGen(8))
	if multWorkers(300, 200, 150) == 1 && runtime.GOMAXPROCS(0) > 1 {
		t.Fatal("large product does not take the concurrent path")
	}
	prev := runtime.GOMAXPROCS(1)
	serial, _ := a.MatrixMult(b)
	runtime.GOMAXPROCS(max(prev, 4))
	parallel, _ := a.MatrixMult(b)
	runtime.GOMAXPROCS(prev)
	for i := range serial.data {
		if serial.data[i] != parallel.data[i] {
			t.Fatalf("value %d differs between 1 and %d goroutines", i, max(prev, 4))
		}
	}
}

func TestWorkersThreshold(t *testing.T) {
	for _, procs := range []int{1, 2, 4, 20} {
		cases := []struct{ m, n, p, want int }{
			{64, 64, 64, 1},
			{65, 64, 64, min(procs, 65)},
			{64, 64, 65, min(procs, 64)},
			{1, 1000, 1000, 1},
			{2, 1000, 1000, min(procs, 2)},
		}
		for _, c := range cases {
			if got := workersFor(c.m, c.n, c.p, procs); got != c.want {
				t.Errorf("workersFor(%d, %d, %d, %d) = %d, want %d", c.m, c.n, c.p, procs, got, c.want)
			}
		}
	}
}

func TestBandRows(t *testing.T) {
	want := [][2]int{{0, 1}, {1, 3}, {3, 5}}
	for b, w := range want {
		if lo, hi := bandRows(b, 3, 5); lo != w[0] || hi != w[1] {
			t.Errorf("band %d of 3 over 5 rows = [%d,%d), want [%d,%d)", b, lo, hi, w[0], w[1])
		}
	}
	for _, c := range [][2]int{{3, 8}, {5, 5}, {7, 20}, {1, 1}} {
		nrow, w := c[0], c[1]
		next := 0
		for b := range w {
			lo, hi := bandRows(b, w, nrow)
			if lo != next || hi < lo || hi > nrow {
				t.Fatalf("band %d of %d over %d rows = [%d,%d)", b, w, nrow, lo, hi)
			}
			next = hi
		}
		if next != nrow {
			t.Fatalf("%d bands over %d rows cover %d", w, nrow, next)
		}
	}
}

func capture(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() { b, _ := io.ReadAll(r); done <- string(b) }()
	f()
	os.Stdout = stdout
	w.Close()
	return <-done
}

func TestPrint(t *testing.T) {
	big := func(i, j int) float64 { return float64(i-j) * 123456.789 }
	cases := []struct {
		r, c int
		gen  func(i, j int) float64
	}{{0, 0, big}, {0, 3, big}, {3, 0, big}, {1, 1, big}, {4, 3, intGen(4)}, {5, 6, big}}
	for _, c := range cases {
		m, ref := pair(c.r, c.c, c.gen)
		got, want := capture(t, m.Print), capture(t, ref.Print)
		if got != want {
			t.Errorf("%dx%d: got %q, want %q", c.r, c.c, got, want)
		}
	}
}

var sizes = []int{64, 256, 512}

func benchSizes(b *testing.B, f func(b *testing.B, n int)) {
	for _, n := range sizes {
		b.Run(fmt.Sprint(n), func(b *testing.B) { b.ReportAllocs(); f(b, n) })
	}
}

func BenchmarkNew(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		for b.Loop() {
			New(n, n)
		}
	})
}

func BenchmarkRefNew(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		for b.Loop() {
			refNew(n, n)
		}
	})
}

func BenchmarkGenerate(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		m := New(n, n)
		for b.Loop() {
			m.Generate()
		}
	})
}

func BenchmarkRefGenerate(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		m := refNew(n, n)
		for b.Loop() {
			m.Generate()
		}
	})
}

func BenchmarkScalarMult(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		m, _ := pair(n, n, realGen(1))
		for b.Loop() {
			m.ScalarMult(1.0000001)
		}
	})
}

func BenchmarkRefScalarMult(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		_, m := pair(n, n, realGen(1))
		for b.Loop() {
			m.ScalarMult(1.0000001)
		}
	})
}

func BenchmarkScalarSum(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		m, _ := pair(n, n, realGen(1))
		for b.Loop() {
			m.ScalarSum(0.5)
		}
	})
}

func BenchmarkRefScalarSum(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		_, m := pair(n, n, realGen(1))
		for b.Loop() {
			m.ScalarSum(0.5)
		}
	})
}

func BenchmarkTranspose(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		m, _ := pair(n, n, realGen(1))
		for b.Loop() {
			m.Transpose()
		}
	})
}

func BenchmarkRefTranspose(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		_, m := pair(n, n, realGen(1))
		for b.Loop() {
			m.Transpose()
		}
	})
}

func BenchmarkMatrixMult(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		x, _ := pair(n, n, realGen(1))
		y, _ := pair(n, n, realGen(2))
		for b.Loop() {
			x.MatrixMult(y)
		}
	})
}

func BenchmarkRefMatrixMult(b *testing.B) {
	benchSizes(b, func(b *testing.B, n int) {
		_, x := pair(n, n, realGen(1))
		_, y := pair(n, n, realGen(2))
		for b.Loop() {
			x.MatrixMult(y)
		}
	})
}

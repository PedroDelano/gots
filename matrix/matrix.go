package matrix

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
)

// Matrix is a rectangular table of float64 values. The values are stored in
// one contiguous row-major slice: value (i, j) is data[i*ncol+j].
type Matrix struct {
	nrow int
	ncol int
	data []float64
}

const (
	// multTile is the block side of the product over k and j: a 128 x 128
	// block of the right factor (128 KiB) stays in a typical L2 cache.
	multTile = 128

	// transposeTile: a 32 x 32 block read plus written is 16 KiB, inside L1.
	transposeTile = 32

	// parallelMinWork: a product of more than this many multiply-adds (m*n*p)
	// runs on several goroutines; at or below it, goroutine start-up costs
	// about as much, so 64 x 64 by 64 x 64 stays on the calling goroutine.
	parallelMinWork = 64 * 64 * 64
)

// Constructor

func New(nrow int, ncol int) Matrix {
	m := Matrix{nrow: nrow, ncol: ncol}
	m.Generate()
	return m
}

// Basic Operations

// Generate resets every value to zero, keeping the shape. Existing storage of
// the right length is reused; new storage is made only when there is none.
func (m *Matrix) Generate() {
	if m.nrow < 0 || m.ncol < 0 {
		// The smaller size is negative here, so make panics with the runtime's
		// own "makeslice: len out of range" error, as a negative size always has.
		m.data = make([]float64, min(m.nrow, m.ncol))
	}
	size := m.nrow * m.ncol
	if m.data != nil && len(m.data) == size {
		clear(m.data)
		return
	}
	m.data = make([]float64, size)
}

// Scalar Operations

func (m *Matrix) ScalarMult(x float64) {
	for i := range m.data {
		m.data[i] *= x
	}
}

func (m *Matrix) ScalarSum(x float64) {
	for i := range m.data {
		m.data[i] += x
	}
}

// Matrix Operations

// Transpose returns a new matrix whose rows are the columns of m, copied
// block by block; m is not changed.
func (m *Matrix) Transpose() Matrix {
	tm := New(m.ncol, m.nrow)
	for i0 := 0; i0 < m.nrow; i0 += transposeTile {
		i1 := min(i0+transposeTile, m.nrow)
		for j0 := 0; j0 < m.ncol; j0 += transposeTile {
			j1 := min(j0+transposeTile, m.ncol)
			transposeBlock(m.data, tm.data, m.nrow, m.ncol, i0, i1, j0, j1)
		}
	}
	return tm
}

// transposeBlock copies rows i0..i1-1, columns j0..j1-1 of the r x c src
// into the c x r dst.
func transposeBlock(src, dst []float64, r, c, i0, i1, j0, j1 int) {
	for i := i0; i < i1; i++ {
		row := src[i*c : i*c+c]
		for j := j0; j < j1; j++ {
			dst[j*r+i] = row[j]
		}
	}
}

// MatrixMult returns m1 x m2; each value sums its terms in increasing k, so
// the result is the same for any tile or goroutine count. Large products are
// split into row bands, one goroutine each, all joined before returning.
func (m1 *Matrix) MatrixMult(m2 Matrix) (Matrix, error) {
	if m1.ncol != m2.nrow {
		return Matrix{}, errors.New("matrix: can only multiply a matrix (m, n) by another (n, p)")
	}
	m3 := New(m1.nrow, m2.ncol)
	w := multWorkers(m1.nrow, m1.ncol, m2.ncol)
	if w == 1 {
		multRows(m1.data, m2.data, m3.data, m1.ncol, m2.ncol, 0, m1.nrow)
		return m3, nil
	}
	multBands(m1.data, m2.data, m3.data, m1.ncol, m2.ncol, m1.nrow, w)
	return m3, nil
}

// multWorkers is how many goroutines compute an m x n by n x p product on
// the current GOMAXPROCS.
func multWorkers(m, n, p int) int {
	return workersFor(m, n, p, runtime.GOMAXPROCS(0))
}

// workersFor is one at or below parallelMinWork, else up to procs and never
// more than the rows, so no band is empty.
func workersFor(m, n, p, procs int) int {
	if m*n*p <= parallelMinWork {
		return 1
	}
	return max(1, min(procs, m))
}

// multBands computes the product's rows split into w bands on w goroutines
// and waits for all of them. One job closure is shared by every goroutine,
// which takes band numbers from a counter until none remain, so the number
// of allocations does not grow with w.
func multBands(a, b, c []float64, n, p, nrow, w int) {
	var wg sync.WaitGroup
	var next atomic.Int64
	job := func() {
		defer wg.Done()
		for band := int(next.Add(1) - 1); band < w; band = int(next.Add(1) - 1) {
			lo, hi := bandRows(band, w, nrow)
			multRows(a, b, c, n, p, lo, hi)
		}
	}
	wg.Add(w)
	for range w {
		go job()
	}
	wg.Wait()
}

// bandRows is the rows lo..hi-1 of band b when nrow rows are split into w
// bands: lo = b*nrow/w, hi = (b+1)*nrow/w. The bands are contiguous,
// disjoint and cover every row once; a band is empty when w > nrow.
func bandRows(b, w, nrow int) (lo, hi int) {
	return b * nrow / w, (b + 1) * nrow / w
}

// multRows adds rows lo..hi-1 of a x b into c (zero on entry), k blocks
// outermost in increasing order so every value gets its terms in order.
func multRows(a, b, c []float64, n, p, lo, hi int) {
	for k0 := 0; k0 < n; k0 += multTile {
		k1 := min(k0+multTile, n)
		for j0 := 0; j0 < p; j0 += multTile {
			j1 := min(j0+multTile, p)
			for i := lo; i < hi; i++ {
				multRowBlock(a[i*n:i*n+n], b, c[i*p:i*p+p], p, k0, k1, j0, j1)
			}
		}
	}
}

// multRowBlock adds a(k) * b(k, j) into crow(j) for k in k0..k1-1 and j in
// j0..j1-1, k outer, so b is read along its rows.
func multRowBlock(arow, b, crow []float64, p, k0, k1, j0, j1 int) {
	cseg := crow[j0:j1]
	for k := k0; k < k1; k++ {
		aik := arow[k]
		bseg := b[k*p+j0 : k*p+j1]
		for j, bv := range bseg {
			cseg[j] += aik * bv
		}
	}
}

// Utils

// Print writes the matrix to standard output in one write.
func (m Matrix) Print() {
	os.Stdout.Write(m.appendText(nil))
}

func (m Matrix) appendText(buf []byte) []byte {
	for i := range m.nrow {
		buf = append(buf, '[')
		for _, val := range m.data[i*m.ncol : i*m.ncol+m.ncol] {
			buf = fmt.Appendf(buf, "%10.4f ", val)
		}
		buf = append(buf, "]\n"...)
	}
	return append(buf, '\n')
}

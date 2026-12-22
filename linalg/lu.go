package linalg

import "math"

// lu is the factorisation P·a = L·U of a square matrix with partial
// pivoting, held in one n x n row-major slice: the multipliers of L below
// the diagonal, U on and above it. perm[i] is the row of a that became row
// i; sign is +1 or -1 by the parity of the row exchanges.
type lu struct {
	n        int
	f        []float64
	perm     []int
	sign     float64
	singular bool
}

// factor factorises a copy of the n x n values a. It stops at the first
// pivot that is exactly zero and marks the factorisation singular.
func factor(a []float64, n int) lu {
	d := lu{n: n, f: append([]float64(nil), a...), perm: make([]int, n), sign: 1}
	for i := range d.perm {
		d.perm[i] = i
	}
	for k := range n {
		d.swapRows(k, d.pivotRow(k))
		if d.f[k*n+k] == 0 {
			d.singular = true
			return d
		}
		d.eliminate(k)
	}
	return d
}

// pivotRow is the first row at or below k holding the largest absolute
// value of column k.
func (d *lu) pivotRow(k int) int {
	p := k
	for i := k + 1; i < d.n; i++ {
		if math.Abs(d.f[i*d.n+k]) > math.Abs(d.f[p*d.n+k]) {
			p = i
		}
	}
	return p
}

// swapRows exchanges rows k and p, recording the exchange.
func (d *lu) swapRows(k, p int) {
	if p == k {
		return
	}
	n := d.n
	for j := range n {
		d.f[k*n+j], d.f[p*n+j] = d.f[p*n+j], d.f[k*n+j]
	}
	d.perm[k], d.perm[p] = d.perm[p], d.perm[k]
	d.sign = -d.sign
}

// eliminate stores the multipliers of column k below the pivot and
// subtracts their multiples of row k from the rows below.
func (d *lu) eliminate(k int) {
	n := d.n
	for i := k + 1; i < n; i++ {
		l := d.f[i*n+k] / d.f[k*n+k]
		d.f[i*n+k] = l
		for j := k + 1; j < n; j++ {
			d.f[i*n+j] -= l * d.f[k*n+j]
		}
	}
}

// det is sign(P) times the product of U's diagonal; 0 when singular.
func (d *lu) det() float64 {
	if d.singular {
		return 0
	}
	p := d.sign
	for k := range d.n {
		p *= d.f[k*d.n+k]
	}
	return p
}

// solve returns x with a·x = b for the n x k row-major b; the
// factorisation is not singular.
func (d *lu) solve(b []float64, k int) []float64 {
	x := make([]float64, d.n*k)
	col := make([]float64, d.n)
	for c := range k {
		for i := range d.n {
			col[i] = b[d.perm[i]*k+c]
		}
		d.substitute(col)
		for i := range d.n {
			x[i*k+c] = col[i]
		}
	}
	return x
}

// substitute solves L·U·v = col in place, forward then backward.
func (d *lu) substitute(v []float64) {
	n := d.n
	for i := range n {
		for j := range i {
			v[i] -= d.f[i*n+j] * v[j]
		}
	}
	for i := n - 1; i >= 0; i-- {
		for j := i + 1; j < n; j++ {
			v[i] -= d.f[i*n+j] * v[j]
		}
		v[i] /= d.f[i*n+i]
	}
}

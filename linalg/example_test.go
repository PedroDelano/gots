package linalg_test

import (
	"fmt"

	"example.com/linalg"
	"example.com/matrix"
)

func ExampleInv() {
	a, _ := matrix.Array([][]float64{{2, 0}, {0, 4}})
	inv, _ := linalg.Inv(a)
	fmt.Println(inv.ToRows())
	_, err := linalg.Inv(matrix.Ones(2, 2))
	fmt.Println(err)
	// Output:
	// [[0.5 0] [0 0.25]]
	// linalg: singular matrix
}

func ExampleSolve() {
	a, _ := matrix.Array([][]float64{{3, 1}, {1, 2}})
	b, _ := matrix.Array([][]float64{{9}, {8}})
	x, _ := linalg.Solve(a, b)
	fmt.Println(x.ToRows())
	// Output: [[2] [3]]
}

func ExampleDet() {
	a, _ := matrix.Array([][]float64{{1, 2}, {3, 4}})
	fmt.Printf("%.4f\n", must(linalg.Det(a)))
	fmt.Println(linalg.Det(matrix.Ones(2, 2)))
	// Output:
	// -2.0000
	// 0 <nil>
}

func must(v float64, _ error) float64 { return v }

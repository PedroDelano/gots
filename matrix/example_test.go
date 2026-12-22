package matrix_test

import (
	"fmt"

	"example.com/matrix"
)

func ExampleArray() {
	m, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	fmt.Println(m.Shape())
	_, err := matrix.Array([][]float64{{1, 2}, {3}})
	fmt.Println(err)
	// Output:
	// 2 3
	// matrix: inhomogeneous shape: row 1 has 1 values, row 0 has 2
}

func ExampleZeros() { fmt.Println(matrix.Zeros(1, 2).ToRows()) /* Output: [[0 0]] */ }

func ExampleOnes() { fmt.Println(matrix.Ones(2, 1).ToRows()) /* Output: [[1] [1]] */ }

func ExampleFull() { fmt.Println(matrix.Full(1, 2, 7).ToRows()) /* Output: [[7 7]] */ }

func ExampleIdentity() { fmt.Println(matrix.Identity(2).ToRows()) /* Output: [[1 0] [0 1]] */ }

func ExampleEye() { fmt.Println(matrix.Eye(2, 3, 1).ToRows()) /* Output: [[0 1 0] [0 0 1]] */ }

func ExampleArange() {
	fmt.Println(matrix.Arange(0, 1, 0.25).ToRows()) /* Output: [[0 0.25 0.5 0.75]] */
}

func ExampleLinspace() {
	fmt.Println(matrix.Linspace(0, 1, 5).ToRows()) /* Output: [[0 0.25 0.5 0.75 1]] */
}

func ExampleMatrix_Shape() { fmt.Println(matrix.Zeros(2, 3).Shape()) /* Output: 2 3 */ }

func ExampleMatrix_At() {
	m, _ := matrix.Array([][]float64{{1, 2}, {3, 4}})
	fmt.Println(m.At(0, 1), m.At(-1, -1))
	// Output: 2 4
}

func ExampleMatrix_Set() {
	m := matrix.Zeros(2, 2)
	m.Set(-1, 0, 5)
	fmt.Println(m.ToRows())
	// Output: [[0 0] [5 0]]
}

func ExampleMatrix_ToSlice() { fmt.Println(matrix.Eye(2, 2, 0).ToSlice()) /* Output: [1 0 0 1] */ }

func ExampleMatrix_ToRows() { fmt.Println(matrix.Ones(2, 2).ToRows()) /* Output: [[1 1] [1 1]] */ }

func ExampleMatrix_Reshape() {
	m, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	r, _ := m.Reshape(-1, 2)
	fmt.Println(r.ToRows())
	_, err := m.Reshape(4, 2)
	fmt.Println(err)
	// Output:
	// [[1 2] [3 4] [5 6]]
	// matrix: cannot reshape array of size 6 into shape (4, 2)
}

func ExampleMatrix_Flatten() {
	fmt.Println(matrix.Identity(2).Flatten().ToRows()) /* Output: [[1 0 0 1]] */
}

func ExampleAdd() {
	a, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	b, _ := matrix.Array([][]float64{{10, 20, 30}})
	s, _ := matrix.Add(a, b)
	fmt.Println(s.ToRows())
	// Output: [[11 22 33] [14 25 36]]
}

func ExampleSub() {
	s, _ := matrix.Sub(matrix.Ones(1, 2), matrix.Full(1, 1, 3))
	fmt.Println(s.ToRows())
	// Output: [[-2 -2]]
}

func ExampleMul() {
	s, _ := matrix.Mul(matrix.Arange(1, 3, 1), matrix.Full(2, 1, 2))
	fmt.Println(s.ToRows())
	// Output: [[2 4] [2 4]]
}

func ExampleDiv() {
	s, _ := matrix.Div(matrix.Arange(-1, 2, 1), matrix.Zeros(1, 1))
	fmt.Println(s.ToRows())
	// Output: [[-Inf NaN +Inf]]
}

func ExampleMatrix_AddScalar() {
	fmt.Println(matrix.Ones(1, 2).AddScalar(2).ToRows()) /* Output: [[3 3]] */
}

func ExampleMatrix_SubScalar() {
	fmt.Println(matrix.Ones(1, 2).SubScalar(2).ToRows()) /* Output: [[-1 -1]] */
}

func ExampleMatrix_MulScalar() {
	fmt.Println(matrix.Ones(1, 2).MulScalar(2).ToRows()) /* Output: [[2 2]] */
}

func ExampleMatrix_DivScalar() {
	fmt.Println(matrix.Ones(1, 2).DivScalar(4).ToRows()) /* Output: [[0.25 0.25]] */
}

func ExampleMatrix_Sum() { fmt.Println(matrix.Arange(1, 7, 1).Sum()) /* Output: 21 */ }

func ExampleMatrix_Mean() {
	fmt.Println(matrix.Arange(1, 7, 1).Mean(), matrix.Zeros(0, 3).Mean()) /* Output: 3.5 NaN */
}

func ExampleMatrix_Min() {
	fmt.Println(matrix.Arange(1, 7, 1).Min())
	fmt.Println(matrix.Zeros(0, 3).Min())
	// Output:
	// 1 <nil>
	// 0 matrix: zero-size array to reduction operation minimum which has no identity
}

func ExampleMatrix_Max() { fmt.Println(matrix.Arange(1, 7, 1).Max()) /* Output: 6 <nil> */ }

func ExampleMatrix_SumAxis() {
	m, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	s0, _ := m.SumAxis(0)
	s1, _ := m.SumAxis(-1)
	fmt.Println(s0.ToRows(), s1.ToRows())
	// Output: [[5 7 9]] [[6] [15]]
}

func ExampleMatrix_MeanAxis() {
	m, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	s, _ := m.MeanAxis(0)
	fmt.Println(s.ToRows())
	// Output: [[2.5 3.5 4.5]]
}

func ExampleMatrix_MinAxis() {
	m, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	s, _ := m.MinAxis(-1)
	fmt.Println(s.ToRows())
	// Output: [[1] [4]]
}

func ExampleMatrix_MaxAxis() {
	m, _ := matrix.Array([][]float64{{1, 2, 3}, {4, 5, 6}})
	_, err := m.MaxAxis(2)
	fmt.Println(err)
	// Output: matrix: axis 2 is out of bounds for array of dimension 2
}

func ExampleDot() {
	a, _ := matrix.Array([][]float64{{1, 2}, {3, 4}})
	p, _ := matrix.Dot(a, matrix.Identity(2))
	fmt.Println(p.ToRows())
	// Output: [[1 2] [3 4]]
}

func ExampleMatmul() {
	_, err := matrix.Matmul(matrix.Ones(2, 3), matrix.Ones(2, 3))
	fmt.Println(err)
	// Output: matrix: can only multiply a matrix (m, n) by another (n, p)
}

func ExampleMatrix_T() { fmt.Println(matrix.Arange(1, 4, 1).T().ToRows()) /* Output: [[1] [2] [3]] */ }

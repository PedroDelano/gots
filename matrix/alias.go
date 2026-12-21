package matrix

// Dot returns exactly what a.MatrixMult(b) returns, as np.dot of 2-D arrays.
func Dot(a, b Matrix) (Matrix, error) { return a.MatrixMult(b) }

// Matmul returns exactly what a.MatrixMult(b) returns, as np.matmul.
func Matmul(a, b Matrix) (Matrix, error) { return a.MatrixMult(b) }

// T returns exactly what Transpose returns, as ndarray.T.
func (m Matrix) T() Matrix { return m.Transpose() }

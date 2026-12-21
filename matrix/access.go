package matrix

import "fmt"

// Shape returns the number of rows and of columns.
func (m Matrix) Shape() (int, int) { return m.nrow, m.ncol }

// index turns a position counted from either end into one counted from the
// start, stopping the program when it lies outside -size..size-1.
func index(axis, i, size int) int {
	if i < -size || i >= size {
		panic(fmt.Sprintf("matrix: index %d is out of bounds for axis %d with size %d", i, axis, size))
	}
	if i < 0 {
		return i + size
	}
	return i
}

// offset is where value (i, j) is stored; rows are checked first.
func (m Matrix) offset(i, j int) int {
	r := index(0, i, m.nrow)
	c := index(1, j, m.ncol)
	return r*m.ncol + c
}

// At returns value (i, j); a negative index counts from the end.
func (m Matrix) At(i, j int) float64 { return m.data[m.offset(i, j)] }

// Set changes value (i, j) to v in place; a negative index counts from the end.
func (m *Matrix) Set(i, j int, v float64) { m.data[m.offset(i, j)] = v }

// ToSlice returns a copy of the values in row-major order.
func (m Matrix) ToSlice() []float64 {
	return append(make([]float64, 0, len(m.data)), m.data...)
}

// ToRows returns a copy of the values, one fresh slice per row.
func (m Matrix) ToRows() [][]float64 {
	rows := make([][]float64, m.nrow)
	for i := range rows {
		rows[i] = append(make([]float64, 0, m.ncol), m.data[i*m.ncol:(i+1)*m.ncol]...)
	}
	return rows
}

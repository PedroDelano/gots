# GoTS

A Golang time series analysis and forecasting library.

## Requirements

Go 1.24.5 or newer (see `go.mod`).

## Usage

Run the demonstration program from the repository root:

    go run .

## Tests and benchmarks

    cd matrix && go test ./...                                  # the tests
    cd matrix && go test -race ./...                            # with the race detector (needs a C compiler)
    cd matrix && go test -run '^$' -bench . -benchmem -count 5  # the benchmarks

## NumPy equivalents

| NumPy | GoTS |
| --- | --- |
| `np.array(rows)` | `matrix.Array(rows)` |
| `np.zeros((r, c))` | `matrix.Zeros(r, c)` |
| `np.ones((r, c))` | `matrix.Ones(r, c)` |
| `np.full((r, c), v)` | `matrix.Full(r, c, v)` |
| `np.identity(n)` | `matrix.Identity(n)` |
| `np.eye(n, m, k)` | `matrix.Eye(n, m, k)` |
| `np.arange(start, stop, step)` | `matrix.Arange(start, stop, step)` |
| `np.linspace(start, stop, num)` | `matrix.Linspace(start, stop, num)` |
| `a.shape` | `a.Shape()` |
| `a[i, j]` | `a.At(i, j)` |
| `a[i, j] = v` | `a.Set(i, j, v)` |
| `a.tolist()` | `a.ToRows()` |
| `a.ravel().tolist()` | `a.ToSlice()` |
| `np.reshape(a, (r, c))` | `a.Reshape(r, c)` |
| `a.flatten()` | `a.Flatten()` |
| `a + b`, `a - b`, `a * b`, `a / b` | `matrix.Add(a, b)`, `matrix.Sub(a, b)`, `matrix.Mul(a, b)`, `matrix.Div(a, b)` |
| `a + x`, `a - x`, `a * x`, `a / x` | `a.AddScalar(x)`, `a.SubScalar(x)`, `a.MulScalar(x)`, `a.DivScalar(x)` |
| `np.sum(a)`, `np.mean(a)`, `np.min(a)`, `np.max(a)` | `a.Sum()`, `a.Mean()`, `a.Min()`, `a.Max()` |
| `np.sum(a, axis, keepdims=True)` | `a.SumAxis(axis)` |
| `np.mean(a, axis, keepdims=True)` | `a.MeanAxis(axis)` |
| `np.min(a, axis, keepdims=True)` | `a.MinAxis(axis)` |
| `np.max(a, axis, keepdims=True)` | `a.MaxAxis(axis)` |
| `np.dot(a, b)` | `matrix.Dot(a, b)` |
| `np.matmul(a, b)` | `matrix.Matmul(a, b)` |
| `a.T` | `a.T()` |
| `np.linalg.inv(a)` | `linalg.Inv(a)` |
| `np.linalg.solve(a, b)` | `linalg.Solve(a, b)` |
| `np.linalg.det(a)` | `linalg.Det(a)` |
| `np.polyfit(x, y, deg)` | `polyfit.Polyfit(x, y, deg)` |
| `np.polyval(p, x)` | `polyfit.Polyval(p, x)` |

The linear algebra and polynomial fit tests:

    cd linalg && go test ./...
    cd polyfit && go test ./...

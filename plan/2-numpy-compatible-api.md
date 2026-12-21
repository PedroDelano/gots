# Run 2 — `numpy-compatible-api`

## Objective
> Work on PedroDelano/gots#5: Numpy compatibility
> https://github.com/PedroDelano/gots/issues/5

The human chose (answer "recon", taken as "recommended", see Decisions) a
NumPy-style API for GoTS whose results match NumPy's on the same input. Concretely:

1. **Array creation** (package `example.com/matrix`, new functions; every
   existing function keeps working unchanged):
   - `Array(rows [][]float64) (Matrix, error)`: `np.array` of a 2-D list.
     The values are copied, so changing `rows` afterwards does not change
     the matrix. Ragged rows are refused. No rows gives a 0×0 matrix, and
     `r` empty rows give an `r`×0 one.
   - `Zeros(r, c)`, `Ones(r, c)`, `Full(r, c, v)`, `Identity(n)`,
     `Eye(n, m, k)` (ones on the `k`-th diagonal, `k > 0` above and `k < 0`
     below, as `np.eye(N, M, k)`).
   - `Arange(start, stop, step float64) Matrix`: a 1×`n` row with
     `n = max(0, ceil((stop - start) / step))` and value `i` equal to
     `start + i*step`, as `np.arange`.
   - `Linspace(start, stop float64, num int) Matrix`: a 1×`num` row,
     endpoint included, step `(stop - start) / (num - 1)`, the last value
     exactly `stop`. `num = 1` gives `[start]` and `num = 0` an empty row,
     as `np.linspace`.
2. **Reading values back and reshaping:**
   - `Shape() (int, int)`.
   - `At(i, j) float64` and `Set(i, j, v)`, with negative indices counting
     from the end as in NumPy (`-1` is the last row or column).
   - `ToRows() [][]float64` and `ToSlice() []float64`, both row-major copies.
   - `Reshape(r, c) (Matrix, error)`: one of `r`, `c` may be `-1` and is
     then inferred, as `np.reshape`.
   - `Flatten() Matrix`: a 1×`r·c` row in row-major order, as
     `ndarray.flatten`.
3. **Element-wise arithmetic:**
   - `Add`, `Sub`, `Mul`, `Div(a, b Matrix) (Matrix, error)` with NumPy
     broadcasting on 2-D shapes. Two shapes broadcast when, in each
     dimension, the sizes are equal or one of them is 1. The result has the
     larger size in each dimension, and a size-1 dimension is repeated.
   - The scalar forms `AddScalar`, `SubScalar`, `MulScalar`,
     `DivScalar(x) Matrix` return a new matrix, as `a + 2` does in NumPy.
     The in-place `ScalarSum` and `ScalarMult` stay as they are.
   - Division follows IEEE 754 as NumPy does: `x/0` is `±Inf` and `0/0` is
     `NaN`. Neither is an error and neither stops the program.
4. **Reductions:**
   - `Sum() float64`, `Mean() float64`, `Min() (float64, error)`,
     `Max() (float64, error)` over the whole matrix.
   - `SumAxis`, `MeanAxis`, `MinAxis`, `MaxAxis(axis int) (Matrix, error)`
     with NumPy's `keepdims=True` shapes: axis 0 gives 1×`c` and axis 1
     gives `r`×1. Axis `-1` means 1 and `-2` means 0, as in NumPy.
   - Edge cases follow NumPy: the sum of nothing is 0, the mean of nothing
     is `NaN`, and min/max over nothing is refused. A `NaN` among the values
     makes min/max `NaN`.
5. **Products and transpose:** `Dot(a, b)` and `Matmul(a, b)
   (Matrix, error)` return exactly what `a.MatrixMult(b)` returns, error
   text included. `T() Matrix` returns exactly what `Transpose()` returns.
6. **Linear algebra** (fills the empty `linalg/linalg.go`):
   - `Inv(a) (Matrix, error)`, `Solve(a, b Matrix) (Matrix, error)` (with
     `b` an `n`×`k` matrix) and `Det(a) (float64, error)`, as
     `numpy.linalg.inv`, `solve` and `det`.
   - Non-square input is refused by all three. `Solve` also refuses a `b`
     whose rows differ from `a`'s.
   - `Inv` and `Solve` refuse a singular matrix, NumPy's `LinAlgError`.
     `Det` of a singular matrix is 0, as in NumPy.
   - `Det` of 0×0 is 1. `Inv` of 0×0 is 0×0.
   - The method is LU with partial pivoting, the factorisation NumPy's
     LAPACK uses. A matrix counts as singular exactly when an exactly-zero
     pivot appears, which is LAPACK's rule.
7. **Polynomial fit** (rebuilds the non-building `polyfit/main.go` on the
   current matrix component):
   - `Polyfit(x, y []float64, deg int) ([]float64, error)` returns `deg + 1`
     coefficients, highest power first, as `numpy.polyfit(x, y, deg)`.
   - `Polyval(p, x []float64) []float64` evaluates the polynomial at each
     `x`, highest power first, as `numpy.polyval`. An empty `p` gives zeros.
   - `PolynomialFit(y []float64, deg int) ([]float64, error)` stays as the
     time-series trend fit (DESIGN.md UC-1). It is `Polyfit` with `x` set to
     the times `1, 2, …, n`, so degree now means the highest power and the
     coefficients come highest power first.
   - `Polyfit` refuses, with an explanation and no coefficients:
     - `deg < 0`;
     - an empty `x`;
     - `x` and `y` of different lengths;
     - a fit the `x` values cannot determine. This is exactly where
       `numpy.polyfit` warns `RankWarning`: the design matrix, with each
       column scaled to unit norm, has rank below `deg + 1` when singular
       values below `len(x)·eps` times the largest count as zero. It always
       covers `deg + 1 > len(x)` and fewer distinct `x` values than
       coefficients.
   - The least-squares solve works on the column-scaled design matrix by an
     orthogonal method (QR or SVD), as NumPy does through `lstsq`, not by
     inverting the normal matrix.
8. **Tests against NumPy reference values:**
   - Every function above has Go tests in its package (`matrix/`, `linalg/`,
     `polyfit/`).
   - The expected values are literals produced by NumPy, each with the
     NumPy expression that produced it in a comment beside it.
   - The tests cover the edge cases named in this list.
   - Each new function also has a runnable Go `Example` with an `// Output:`
     block.
9. **Documentation:** `README.md` gains a section with one table row per
   NumPy function covered (`np.array` → `matrix.Array`, …,
   `np.polyfit` → `polyfit.Polyfit`), followed by the commands that run the
   `linalg` and `polyfit` tests.

## Why
- Issue #5 is titled "Numpy compatibility" and has no body.
- DESIGN.md (§2 Goals) says the library should work "in a style close to
  the well-known numerical libraries of other languages", and the code
  already points at NumPy:
  - `linalg/linalg.go` is an empty package whose only content is the TODO
    "add inverse like https://numpy.org/doc/2.1/reference/generated/numpy.linalg.inv.html";
  - `polyfit/main.go` is a port of `numpy.polyfit` written against a matrix
    API that no longer exists (`GenerateZeroMatrix`, `InvertMatrix`,
    `FlattenMatrix`, `MatrixSize`, …), so it does not build.
- Today `matrix/matrix.go` offers only `New`, `Generate`, `ScalarMult`,
  `ScalarSum`, `Transpose`, `MatrixMult` and `Print`. A developer cannot
  build a matrix from their data or read a value back.
- That blocks the trend fit, the analyst's one user-goal use case (UC-1),
  and DESIGN.md's known gaps D-1 to D-4 all sit there:
  - the meaning of degree;
  - the exact fit;
  - a singular normal matrix stopping the program;
  - the missing inverse.
- NumPy's behaviour settles all four.

## Decisions
- **What "NumPy compatibility" means: option A**, a NumPy-style API whose
  results match NumPy.
  - Asked: "what should \"NumPy compatibility\" mean for GoTS? A
    (recommended): a NumPy-style API whose results match NumPy … B: only
    read and write .npy/.npz files … C: both A and B. D: something
    narrower, with the operations named."
  - The human's answer, verbatim: "recon".
  - Main asked whether that meant the recommended option A and got no
    reply, so main took "recon" as "recommended", i.e. A. **This is an
    interpretation, not a confirmed answer.** The human can correct it at
    approval. Under A, `.npy`/`.npz` files are not part of this ticket.
- **D-1, degree:** the human's choice of A, which settles it the NumPy way.
  `deg` is the highest power, there are `deg + 1` coefficients, `deg >= 0`
  is accepted (degree 0 fits a constant), and coefficients come highest
  power first. This applies to `PolynomialFit` too.
- **D-2, exact fit:** the human's choice of A. Like NumPy, as many
  coefficients as distinct observations is accepted. More is where NumPy
  warns `RankWarning`, and GoTS refuses it (next decision).
- **D-3, fit the `x` values cannot determine:** the human's choice of A
  ("refuse singular"), applied to the fit. My call on how:
  - The refusal is exactly NumPy's `RankWarning` condition.
  - Reason: Go has no warnings. A result NumPy itself flags as
    undetermined should reach the analyst as an error, as DESIGN.md's
    recommendation for D-3 already says, not as numbers.
- **D-4, rebuilding the fit:** the human's choice of A. The fit is
  rebuilt on the current matrix component, the matrix gains
  build-from-values and read-back, and `linalg` offers the inverse. My call
  on how the fit solves:
  - It uses an orthogonal least-squares solve on the column-scaled design,
    not the normal-matrix inverse that DESIGN.md SD-2 draws.
  - Reason: the normal matrix squares the condition number, so from degree
    4 or 5 on equally spaced times its results drift from
    `numpy.polyfit`'s, while NumPy's own method (scaled `lstsq`) stays
    close.
- **Singularity in `Inv`/`Solve`:** my call. An exactly-zero pivot in LU
  with partial pivoting is the rule NumPy inherits from LAPACK `getrf`, so
  near-singular matrices give large numbers in both, as NumPy does.
- **Everything stays 2-D:** my call.
  - GoTS has one array type, the 2-D `Matrix`, and a 1-D type would be a
    second data model.
  - So NumPy's 1-D results are 1×`n` rows (`Arange`, `Linspace`,
    `Flatten`), and axis reductions use NumPy's `keepdims=True` shapes.
  - `Polyfit`/`Polyval` take and return Go slices, because NumPy's own
    inputs and outputs there are 1-D vectors.
- **`Reshape` and `Flatten` return copies, not views:** my call. In GoTS a
  matrix's shape never changes once made (DESIGN.md §4), and a view that
  shares storage under another shape would surprise a Go developer.
- **Two ways a call can fail:** my call.
  - Invalid arguments a developer writes directly stop the program with a
    panic naming the problem, as `New` already does for a negative size and
    as Go does for a bad slice index. These are negative sizes, a zero
    `Arange` step, a negative `Linspace` count and an out-of-range
    `At`/`Set` index.
  - Failures that depend on the data return an error and no result, as
    `MatrixMult` already does. These are ragged rows, shapes that do not
    broadcast, a bad reshape, a bad axis, min/max of nothing, non-square or
    singular input, and fit refusals.
- **Exact error and panic texts:** my call. They follow NumPy's wording
  with the package prefix GoTS already uses (`matrix: …`):

  | Failure | Text |
  |---|---|
  | Shapes do not broadcast | `matrix: operands could not be broadcast together with shapes (2, 3) (2, 2)` |
  | Bad reshape size | `matrix: cannot reshape array of size 6 into shape (4, 2)` |
  | Two `-1` dimensions | `matrix: can only specify one unknown dimension` |
  | Bad axis | `matrix: axis 2 is out of bounds for array of dimension 2` |
  | Min over nothing | `matrix: zero-size array to reduction operation minimum which has no identity` |
  | Max over nothing | the same with `maximum` |
  | Ragged rows | `matrix: inhomogeneous shape: row 1 has 2 values, row 0 has 3` |
  | Negative size (panic) | `matrix: negative dimensions are not allowed` |
  | Zero `Arange` step (panic) | `matrix: arange step must not be zero` |
  | Negative `Linspace` count (panic) | `matrix: number of samples, -1, must be non-negative` |
  | Non-square input | `linalg: last 2 dimensions of the array must be square` |
  | Singular matrix | `linalg: singular matrix` |
  | `Solve` row mismatch | `linalg: b must have as many rows as a` |
  | Negative degree | `polyfit: expected deg >= 0` |
  | Empty `x` | `polyfit: expected non-empty vector for x` |
  | Different lengths | `polyfit: expected x and y to have same length` |
  | Fit not determined | `polyfit: the x values cannot determine 4 coefficients` (the number is `deg + 1`) |

- **`New` keeps today's panic text:** my call. `New` keeps its current
  panic (`runtime error: makeslice: len out of range`), so ticket
  `plan/1-faster-matrix-component.md`'s guarantee and its tests stay true.
  Only the new constructors use the new text.
- **`polyfit.Polyfit` takes only `x`, `y`, `deg`:** my call. It has no
  `rcond`, `full`, `w` or `cov`. Option A named polyfit with NumPy's meaning
  of degree and order, and those parameters change neither. They can come
  later without changing this signature's results.
- **`linalg` becomes its own module, `example.com/linalg`:** my call.
  - It gets a `go.mod` and a `replace` like `matrix` and `polyfit`.
  - Reason: today `linalg` sits in the root module `example.com/main`, which
    itself requires `polyfit`, so `polyfit` could not use it without a
    module cycle.
- **The demonstration program (`main.go`, UC-7) is unchanged:** my call.
  DESIGN.md fixes its output, and the NumPy-style API is shown by the
  runnable `Example` functions and the README table instead.
- **Tolerances against NumPy:** my call.
  - Creation, reshaping, element-wise arithmetic and products must be
    bit-exact. They are the same IEEE operations NumPy does.
  - Reductions must agree to a relative difference of `1e-12`, because
    NumPy sums pairwise and a plain loop rounds differently.
  - `linalg` must agree to `1e-10` on reference inputs with a condition
    number up to `1e3`.
  - `polyfit` must agree to `1e-8` on reference inputs up to degree 5.
  - Integer-valued cases with exact answers must match exactly in every
    package.
- **Reference values are committed literals:** my call. No NumPy or Python
  runs in the Go test suite, so `go test` needs only Go. The run generates
  the literals with NumPy where it has it, and otherwise derives them
  analytically and says so in its report.
- **One `feature` ticket:** my call.
  - It adds operations, so it is not a fix or a change.
  - It is not architectural: only one Dafny module exists
    (`docs/formal/dafny/matrix.dfy`), and an architectural change needs more
    than 10.
  - It is not from scratch: the code and `docs/formal/` exist.

## Constraints
- Every existing public function of `matrix` keeps its signature,
  behaviour, error text and speed: `New`, `Generate`, `ScalarMult`,
  `ScalarSum`, `Transpose`, `MatrixMult`, `Print`, the `Matrix` type. This
  is DESIGN.md R-1 to R-4 and INV-1 to INV-4, and the guarantees of
  `plan/1-faster-matrix-component.md`. In particular:
  - `matrix/matrix_test.go`'s existing tests and benchmarks pass unchanged;
  - `Dot`/`Matmul` reuse `MatrixMult`'s kernel, with no second product
    implementation.
- New operations never change their operands. Only `Set`, `ScalarMult`,
  `ScalarSum` and `Generate` change a matrix in place, and none of them
  changes its shape.
- A `Matrix` made by any new function has `len(data) == nrow*ncol`, holds
  its own storage, and works with every existing operation, `Print`
  included.
- `go run .` at the repository root prints exactly what it prints at
  commit `7464ac6`.
- There are no dependencies outside the Go standard library: no gonum, no
  cgo, no BLAS/LAPACK.
- Every module still declares `go 1.24.5`.
- `docs/formal/alloy/` and `DESIGN.md` belong to the architect, who updates
  them from `## Rules` below.

## Purpose
The analyst ends with the same numbers NumPy would give them, computed in
Go: arrays built from their data, combined, reduced and solved, and the
trend coefficients of their time series.

## Rules
R1. (R-3, UC-4) A developer can build a matrix from their own rows of
    values, or as zeros, ones, one repeated value, an identity, a shifted
    diagonal, an evenly stepped range or evenly spaced points. Each holds
    exactly the values NumPy's namesake builds. Rows of unequal length are
    refused with an explanation, and nothing is built.
R2. Asking for a negative size, a zero range step, a negative number of
    points, or a position outside the matrix stops the program with a
    message naming the problem.
R3. A developer can read every value of a matrix back, one at a time or all
    together, and can set one value. Setting a value changes only that
    value, never the shape.
R4. (R-4, INV-1) A matrix can be reshaped to any shape holding the same
    number of values, one dimension optionally inferred, with the values in
    the same row-major order. Any other shape is refused with an
    explanation. The result is a new matrix and the source is unchanged.
R5. (R-4) Adding, subtracting, multiplying or dividing two matrices, value
    by value, succeeds exactly when their shapes broadcast as in NumPy.
    The result has the broadcast shape and NumPy's values, and the
    operands are unchanged. Otherwise the request is refused with an
    explanation naming both shapes, and nothing is produced. Division by
    zero gives infinity or not-a-number, as NumPy does, and is never
    refused.
R6. A matrix can be summed, averaged, or have its minimum or maximum taken,
    over all its values or along either axis, giving NumPy's values.
    - A sum of nothing is zero and an average of nothing is not-a-number.
    - A minimum or maximum of nothing is refused with an explanation.
    - A not-a-number among the values makes a minimum or maximum
      not-a-number.
    - An axis other than the two a matrix has is refused.
R7. (R-1, R-2) The NumPy names for the product and the transpose give
    exactly the existing product and transpose, refusals included.
R8. (D-4) A developer can invert a square matrix, solve a square system for
    one or more right-hand sides, and take a square matrix's determinant,
    with NumPy's results.
    - Non-square input is refused with an explanation, and so is a
      right-hand side whose rows differ from the matrix's.
    - A singular matrix is refused for inversion and solving.
    - A singular matrix's determinant is zero, not a refusal.
R9. (R-5, D-1, D-4, UC-1) An analyst can fit a polynomial of a chosen
    degree to any points (x, y) by least squares. They receive degree + 1
    coefficients, highest power first, equal to `numpy.polyfit`'s. A time
    series' trend is the same fit with the observations at times 1, 2, …,
    n. Degree means the highest power, and degree 0 fits a constant.
R10. (R-6, R-7, INV-5, D-2, D-3) A fit is refused with an explanation, and
    no coefficients are returned, when:
    - the degree is negative;
    - there are no points;
    - x and y differ in length;
    - the x values cannot determine the coefficients.
    The last case covers more coefficients than points and fewer distinct
    x values than coefficients. A fit through exactly as many distinct
    points as coefficients is accepted. A fit never stops the program.
R11. An analyst can evaluate a polynomial, given highest power first, at
    any points, with `numpy.polyval`'s values.

## Specification focus
- **Properties to prove** (Dafny, values as `real`):
  - **Creation:** `Array` copies its rows, preserves order and shape, and
    refuses ragged input exactly when two rows differ in length. `Zeros`,
    `Ones`, `Full`, `Eye(n, m, k)` (value `(i, j)` is 1 exactly when
    `j - i == k`), `Arange` (length `max(0, ceil((stop-start)/step))`,
    value `start + i*step`) and `Linspace` (`num` values, first `start`,
    last `stop`, interior `start + i*step`) give the stated shape and
    values. Negative sizes, a zero step and a negative count are outside
    `requires`, and a panic is checked explicitly.
  - **Indexing:** a negative index `i` maps to `i + r` and is in range
    exactly when `-r <= i < r`. `Set` changes one flat cell and no other.
  - **Reshape:** it succeeds exactly when the target size (after inferring
    one `-1`) equals `r·c`, and the flat value sequence is unchanged.
    `Flatten`, `ToSlice` and `ToRows` are the identity on that sequence.
  - **Broadcasting:** it succeeds exactly when, per dimension, the sizes
    are equal or one is 1. Result value `(i, j)` is
    `op(a(i mod-or-0, j mod-or-0), b(…))`, i.e. a size-1 dimension reads
    index 0. Operands are never in a `modifies` clause.
  - **Reductions:** `SumAxis(0)` is 1×`c` with value `j` the sum over `i`,
    and `SumAxis(1)` is `r`×1. Mean is sum/count. Min/max refusal happens
    exactly on a zero-length reduction. Axis normalisation maps -1 to 1 and
    -2 to 0, and refuses anything else.
  - **`Dot`/`Matmul`/`T`** equal `MatrixMult`/`Transpose`, reusing the
    existing `MatrixModel` definitions.
  - **LU with partial pivoting:** `P·A = L·U`, with `L` unit lower
    triangular and `U` upper triangular. The result is "singular" exactly
    when some `U(k, k) == 0`. `Det = sign(P) · Π U(k, k)`, so `Det` is 0
    exactly when singular. `Solve` returns `X` with `A·X = B` whenever not
    singular, and `Inv` is `Solve(A, I)`. Non-square input is refused
    before any work.
  - **Polyfit:**
    - The refusal conditions are total and checked in the order deg, empty,
      lengths, rank.
    - When accepted, the coefficients minimise the sum of squared residuals
      (the residual is orthogonal to the design's columns), have length
      `deg + 1`, and come highest power first.
    - `PolynomialFit(y, d) == Polyfit([1..n], y, d)`.
    - `Polyval` is Horner's rule and equals `Σ p[k]·x^(len-1-k)`.
    - Rank detection on scaled singular values is a floating-point property
      and is outside the `real` model. Model it as a parameter (a
      `rank` oracle) and test it in Go.
- **Design IDs touched:**
  - Requirements R-3, R-4, R-5, R-6, R-7, plus new ones from R1–R11 above.
  - Use cases UC-1, UC-4, UC-5, plus new ones for building from values,
    reading back, reshaping, element-wise arithmetic, reductions and
    linear algebra.
  - Invariants INV-1, INV-4, INV-5.
  - Decisions D-1, D-2, D-3 and D-4, all settled by this ticket.
  - SD-2 changes from the inverse of the normal matrix to an orthogonal
    least-squares solve.
  - The non-goal "matrix inversion as a public operation" is removed.
  - Unchanged: R-1, R-2, INV-2, INV-3, UC-2, UC-3, UC-6, UC-7.
- **Existing `docs/formal` modules:**
  - `docs/formal/dafny/matrix.dfy` (`MatrixModel`) is extended with
    creation, indexing, reshape, broadcasting and reductions. Its existing
    lemmas stay verified.
  - `docs/formal/quint/matrix_mult.qnt` is unchanged. Nothing new is
    concurrent, and the new functions add no goroutines.
  - New modules are expected for `linalg` (for example
    `docs/formal/dafny/linalg.dfy`) and `polyfit` (for example
    `docs/formal/dafny/polyfit.dfy`).
  - `docs/formal/README.md` gets one row per module. Keep `docs/formal`
    updated and verified.

## Acceptance
- [ ] `cd matrix && go build ./... && go vet ./... && go test ./...` prints
      `ok  example.com/matrix`. The tests from before this run still pass
      unchanged.
- [ ] `cd linalg && go build ./... && go vet ./... && go test ./...` prints
      `ok  example.com/linalg`. The same in `polyfit/` prints
      `ok  example.com/polyfit`. `polyfit/` builds, which it does not today.
- [ ] The tests check these exact results:

      | Call | Result |
      |---|---|
      | `Array([[1,2,3],[4,5,6]])` | shape `(2, 3)`, `At(-1, -1) == 6` |
      | `Array([[1,2],[3]])` | error `matrix: inhomogeneous shape: row 1 has 1 values, row 0 has 2` |
      | `Eye(2, 3, 1)` | `[[0,1,0],[0,0,1]]` |
      | `Arange(0, 1, 0.25)` | `[[0, 0.25, 0.5, 0.75]]` |
      | `Linspace(0, 1, 5)` | `[[0, 0.25, 0.5, 0.75, 1]]` |
      | `Linspace(2, 3, 1)` | `[[2]]` |
      | `Linspace(2, 3, 0)` | shape `(1, 0)` |
      | `Zeros(-1, 2)` | panics with `matrix: negative dimensions are not allowed` |
      | `Reshape(3, -1)` of the 2×3 above | `[[1,2],[3,4],[5,6]]` |
      | `Reshape(4, 2)` of the 2×3 above | error `matrix: cannot reshape array of size 6 into shape (4, 2)` |
      | `Add` of the 2×3 and `[[10,20,30]]` | `[[11,22,33],[14,25,36]]` |
      | `Add` of the 2×3 and `[[100],[200]]` | `[[101,102,103],[204,205,206]]` |
      | `Add` of the 2×3 and a 2×2 | error `matrix: operands could not be broadcast together with shapes (2, 3) (2, 2)`, zero-value result |
      | `DivScalar(0)` of `[[1,-1,0]]` | `[[+Inf, -Inf, NaN]]` |
      | `SumAxis(0)` of the 2×3 | `[[5,7,9]]` |
      | `SumAxis(1)` of the 2×3 | `[[6],[15]]` |
      | `Mean()` of the 2×3 | `3.5` |
      | `Min()` / `Max()` of the 2×3 | `1` / `6` |
      | `Min()` of `Zeros(0, 3)` | the `minimum … no identity` error |
      | `MaxAxis(2)` | error `matrix: axis 2 is out of bounds for array of dimension 2` |
      | `Inv([[4,7],[2,6]])` | `[[0.6,-0.7],[-0.2,0.4]]` within `1e-15` |
      | `Det([[4,7],[2,6]])` | `10` within `1e-14` |
      | `Inv([[1,2],[2,4]])` | error `linalg: singular matrix` |
      | `Det([[1,2],[2,4]])` | `0` |
      | `Det` of a 0×0 matrix | `1` |
      | `Inv` of a 2×3 matrix | error `linalg: last 2 dimensions of the array must be square` |
      | `Solve([[3,1],[1,2]], [[9],[8]])` | `[[2],[3]]` |
      | `Polyfit([0,1,2,3], [1,3,5,7], 1)` | `[2, 1]` |
      | `Polyfit([1,2,3], [1,4,9], 2)` | `[1, 0, 0]` within `1e-12` |
      | `Polyfit([1,2,3], [5,5,5], 0)` | `[5]` |
      | `Polyfit([1,1,1], [1,2,3], 1)` | error `polyfit: the x values cannot determine 2 coefficients` |
      | `Polyfit([1,2,3], [1,2,3], 3)` | error `polyfit: the x values cannot determine 4 coefficients` |
      | `Polyfit(x, y, -1)` | error `polyfit: expected deg >= 0` |
      | `Polyfit([], [], 0)` | error `polyfit: expected non-empty vector for x` |
      | `Polyfit` with lengths 3 and 2 | error `polyfit: expected x and y to have same length` |
      | `PolynomialFit([2,4,6,8], 1)` | `[2, 0]` |
      | `Polyval([1,0,-1], [0,1,2,3])` | `[-1, 0, 3, 8]` |

- [ ] The tests also compare against NumPy-generated literals, each with its
      NumPy expression in a comment:
      - seeded non-integer inputs for every function;
      - `Inv`/`Solve`/`Det` on at least one 5×5 matrix with condition
        number near `1e3`, within `1e-10`;
      - `Polyfit` of degree 5 on 50 noisy points at `x = 1..50`, within
        `1e-8` relative. A normal-matrix inverse misses this tolerance.
- [ ] Each test file checks that no new function changes its operands
      (operand values compared before and after).
- [ ] `go doc example.com/matrix`, run inside `matrix/`, lists the new
      functions, and `go test -run Example ./...` passes in each of the
      three modules.
- [ ] `cd matrix && go test -race ./...` prints `ok`.
- [ ] The benchmarks of `plan/1-faster-matrix-component.md`
      (`go test -run '^$' -bench . -benchmem` in `matrix/`) show no
      operation slower than before this run beyond benchmark noise.
- [ ] `go run .` at the repository root prints byte for byte what it prints
      at commit `7464ac6`: `Hello!`, the 4×3 matrix of `10.0000`, its
      transpose, and the 4×4 matrix of `300.0000`.
- [ ] `README.md` has the NumPy-to-GoTS table covering every function in
      Objective items 1–7, and the test commands for `linalg/` and
      `polyfit/`.
- [ ] `grep -rn "gonum\|import \"C\"" --include=*.go .` prints nothing.

## Out of scope
None. The human chose option A, which excludes `.npy`/`.npz` file reading
and writing (options B and C), and this ticket covers all of option A.

## Gate honesty
- **Complexity gate:** it measures Python only, and this change is all Go,
  so the gate does not measure it. Keep the functions small by hand: one
  broadcasting helper shared by the four operations, one reduction helper
  shared across axes, and LU factorisation separate from its three users.
- **Hypothesis probing:** the reviewer's Hypothesis is Python and cannot
  call Go directly. The Go tests with seeded inputs and NumPy literals are
  this change's property tests.
- **Dafny:** a verified specification is self-consistent over `real`. It
  shows the algorithms (broadcast indexing, LU, Horner, least-squares
  optimality) are right, but not that the Go code implements them, and not
  float64 accuracy. The rank test behind the fit's refusal is
  floating-point and is shown only by the Go tests.
- **Matching NumPy:** this is shown only by literals that NumPy produced.
  The sandbox this ticket was written in had neither Go nor NumPy. If the
  run's machine lacks NumPy, only the analytically exact cases in
  Acceptance are confirmed, and the run's report must say which literals
  were not produced by NumPy.
- **Benchmarks:** benchmark comparisons are noisy and only shown live on a
  real machine. Run them with `-count 5` or more.
- **Interpretation of "recon":** taking the human's "recon" as "recommended"
  (option A) is main's reading, not a confirmed answer. Only the human's
  approval of this ticket confirms it.

# Run 1 — `faster-matrix-component`

## Objective
> improve speed

Make the matrix component, `matrix/matrix.go`, faster in every operation it
offers, with its observable behaviour unchanged:

1. **Storage.** Replace the row-of-rows storage (`data [][]float64`, one
   allocation per row) with one contiguous row-major `[]float64` of
   `nrow * ncol` values, so a matrix of any shape is one allocation and
   every operation walks memory in order.
2. **Create (`New`).** One allocation per matrix whatever its shape. A
   negative size still stops the program, as today (see Constraints).
3. **Clear (`Generate`).** When the matrix already has storage of the right
   length, reset it to zeros in place (Go's `clear`) instead of allocating
   new storage; allocate only when there is none yet.
4. **Scale and shift (`ScalarMult`, `ScalarSum`).** One flat loop over the
   contiguous values, no per-row indexing.
5. **Transpose (`Transpose`).** A cache-blocked (tiled) copy, so large
   transposes do not stride across memory for every value.
6. **Multiply (`MatrixMult`).** A cache-friendly kernel on the flat storage:
   loop order i-k-j (or an equivalent that reads the right factor row-wise),
   tiled for cache on large shapes, and, above a size threshold the run
   chooses and documents in a comment, the rows of the product split into
   bands computed concurrently by up to `runtime.GOMAXPROCS(0)` goroutines.
   Small products stay on the calling goroutine. Each value of the product is
   still the sum of left-row times right-column terms added in increasing
   `k`, so the result does not depend on the number of goroutines.
7. **Print (`Print`).** Build the whole matrix's text in a buffer and write
   it to standard output once, instead of one `fmt.Printf` per value, with
   byte-identical output.
8. **Measurement.** Add `matrix/matrix_test.go` with unit tests for every
   operation and Go benchmarks for `New`, `Generate`, `ScalarMult`,
   `ScalarSum`, `Transpose` and `MatrixMult` at 64×64, 256×256 and 512×512.
   The test file keeps a private copy of today's implementation (the
   `[][]float64` storage and the i-j-k `MatrixMult`/`Transpose` loops as
   they are at commit `55f135f`) as the reference the tests compare against
   and the baseline the benchmarks are measured against.

## Why
The human asked to "improve speed". The matrix component is the only code in
GoTS that builds and runs today (`main.go`, the demonstration, uses it; the
trend fit in `polyfit/main.go` does not build, DESIGN.md D-4). Today:

- `New`/`Generate` (`matrix/matrix.go:16-29`) make `nrow + 1` allocations
  per matrix, one slice per row, scattered over the heap.
- `MatrixMult` (`matrix/matrix.go:66-89`) is a naive i-j-k triple loop whose
  inner loop strides down a column of the right factor (`m2.data[k][j]`),
  one cache miss per term on large matrices, on one goroutine.
- `Transpose` (`matrix/matrix.go:51-64`) writes column-wise into the new
  matrix, again one stride per value.
- `Print` (`matrix/matrix.go:93-102`) makes one `fmt.Printf` call, and one
  write to standard output, per value.
- There are no tests and no benchmarks anywhere in the repository, so
  nothing measures speed or guards behaviour today.

Multiplication is also most of the cost of the trend fit (DESIGN.md SD-2:
three products per fit), so a faster product is what the fit will use when
the owner settles D-4.

## Decisions
- Scope is the matrix component only, not the trend fit: the human's
  answer, "recommended", to the question whether "improve speed" covers only
  the matrix component (create, transpose, multiply, scale/shift/clear in
  `matrix/matrix.go`) or also the trend fit (`polyfit/main.go`), with the
  matrix component only as the recommendation. D-1 to D-4 stay open and
  untouched.
- One `change` ticket: my call. This is neither from scratch (the code and
  `docs/formal/alloy/` exist) nor architectural (behaviour is unchanged and
  there are no `docs/formal/dafny/` modules at all).
- Contiguous row-major `[]float64` storage: my call. It is the single change
  that speeds every operation (one allocation, sequential memory) and it is
  invisible to developers, because `data` is unexported.
- The public API stays exactly as it is (`New`, `Generate`, `ScalarMult`,
  `ScalarSum`, `Transpose`, `MatrixMult`, `Print`, the `Matrix` type and the
  error text): my call, so `main.go` and any developer's program keep
  building unchanged. No new public operation is added; "clear" in
  DESIGN.md is today's `Generate`.
- Concurrent multiplication above a size threshold: my call. The machine
  this repository runs on has many cores (`nproc` reports 20), and a product
  of large matrices is the one operation where splitting the work pays.
  Below the threshold the cost of starting goroutines would outweigh it, so
  small products stay serial.
- The order in which each product value is summed stays increasing `k`:
  my call, so the result is the same whatever the number of goroutines or
  the tile size, and matches today's results.
- Exactness is checked as exact equality on integer-valued inputs (where
  every sum is exact in `float64`) and as a relative difference of at most
  `1e-12` against the reference on random real inputs: my call. Go may fuse
  a multiply and an add on some processors differently in two loop shapes,
  so bit-for-bit equality on arbitrary reals is not a fair test of the same
  arithmetic.
- Speed targets (Acceptance) are ratios against the reference kept in the
  test file and run in the same benchmark, not absolute times: my call, so
  they hold on any machine.
- A Go toolchain of at least 1.24.5 (`go.mod`) is needed to run the gates;
  none is installed in the sandbox this ticket was written in: noted, not a
  scoping choice.

## Constraints
- Behaviour is unchanged (DESIGN.md R-1 to R-4, INV-1 to INV-4, UC-2 to
  UC-7): same shapes, same values, same refusal of mismatched factors with
  the same error text `matrix: can only multiply a matrix (m, n) by another
  (n, p)` and the zero-value `Matrix{}` result, operands of `Transpose` and
  `MatrixMult` unchanged, scale/shift/clear in place without changing the
  shape.
- A negative size given to `New` still stops the program with a panic
  (UC-4 ext. 1a). With flat storage `nrow * ncol` can be positive when both
  are negative, so the check must be explicit, not left to `make`.
- Zero sizes still give an empty matrix that every operation accepts, and
  `Print` of it writes exactly what it writes today (a lone blank line for
  zero rows; `[]` per row for zero columns).
- `Print` output is byte-for-byte identical: `[`, each value as `%10.4f `,
  `]` and a newline per row, then one blank line.
- Copying a `Matrix` value still shares its values with the copy, as the
  slice header does today.
- `go run .` at the repository root prints exactly what it prints today.
- No dependency outside the Go standard library. No change to `go.mod`
  files, `main.go`, `polyfit/`, `linalg/`, `docs/formal/alloy/` or
  DESIGN.md.
- No data race: `go test -race` is clean.

## Rules
None: this makes existing operations faster with every outcome a developer
can reach unchanged, so there is no requirement to add or alter.

## Specification focus
Properties to prove for the matrix operations, over a flat row-major model
of a matrix (`values[i * ncol + j]`, `|values| == nrow * ncol`):

- `New(r, c)` with `r, c >= 0` has shape `(r, c)` and only zeros (R-3,
  INV-1, UC-4).
- `Generate` leaves the shape unchanged and every value zero, whether it
  reuses the storage or allocates (UC-5, R-4).
- `ScalarMult(x)` / `ScalarSum(x)`: value `(i, j)` afterwards is `x` times /
  plus value `(i, j)` before; shape unchanged (UC-5, R-4).
- `Transpose` of `(r, c)` is `(c, r)` with value `(j, i)` = source value
  `(i, j)`, for every tile size, including tiles that do not divide the
  shape; the source is unchanged (INV-2, R-2, R-4, UC-3).
- `MatrixMult`: refused exactly when `m1.ncol != m2.nrow` (R-1, INV-3,
  UC-2 ext. 2a); otherwise shape `(m1.nrow, m2.ncol)` and value `(i, j)`
  equals the left-fold over increasing `k` of
  `m1(i, k) * m2(k, j)` from `0.0` — the same expression as today's loop —
  for every tile size and every split of rows into bands; both factors
  unchanged (INV-3, R-2, R-4).
- The row bands of a concurrent product are disjoint and together cover
  every row exactly once, so no two goroutines write the same value.

Design IDs touched: R-1, R-2, R-3, R-4; UC-2, UC-3, UC-4, UC-5, UC-6, UC-7;
INV-1, INV-2, INV-3, INV-4. Not touched: R-5 to R-7, UC-1, INV-5, D-1 to D-4.

Existing `docs/formal` modules: there are no `docs/formal/dafny/` modules
yet; this run adds the matrix component's (for example
`docs/formal/dafny/matrix.dfy`). The Alloy model under `docs/formal/alloy/`
covers shapes and derivations only and needs no change. Keep `docs/formal`
updated and verified.

## Acceptance
- [ ] `cd matrix && go build ./... && go vet ./...` succeeds with no output.
- [ ] `cd matrix && go test ./...` prints `ok` for `example.com/matrix`, and
      the tests cover: every operation on shapes 0×0, 0×3, 3×0, 1×1, 4×3,
      and odd sizes that do not divide any tile size (such as 67×129 times
      129×31); exact equality with the reference on integer-valued inputs;
      a relative difference of at most `1e-12` against the reference on
      seeded random inputs, including a product large enough to take the
      concurrent path; a mismatched product returns the exact error text and
      an empty result; `New(-1, 2)`, `New(2, -1)` and `New(-2, -3)` panic;
      operands of `Transpose` and `MatrixMult` are unchanged; `Print`'s
      captured output equals the reference's byte for byte.
- [ ] `cd matrix && go test -race ./...` prints `ok` with no race reported.
- [ ] `cd matrix && go test -run '^$' -bench . -benchmem` reports, against
      the reference benchmarks in the same run:
      - `MatrixMult` at 512×512 at least 5× faster per operation, and at
        256×256 at least 3× faster;
      - `MatrixMult` with `GOMAXPROCS=1` (`go test -cpu 1 ...`) at 512×512
        still at least 2× faster, so the gain is not only from cores;
      - `Transpose` at 512×512 no slower, and `New`, `MatrixMult` and
        `Transpose` at 1 allocation per operation for a serial result
        (the reference makes `nrow + 1`);
      - `Generate` on a matrix that already has storage at 0 allocations
        per operation;
      - `ScalarMult` and `ScalarSum` at 512×512 no slower than the
        reference.
- [ ] `go run .` at the repository root prints `Hello!`, a 4×3 matrix of
      `10.0000`, its 3×4 transpose and a 4×4 matrix of `300.0000`, byte for
      byte as at commit `55f135f`.
- [ ] `git diff 55f135f -- main.go polyfit linalg go.mod matrix/go.mod
      docs/formal/alloy` is empty.
- [ ] The run's report lists the benchmark table before and after (the
      reference and the new code side by side).

## Out of scope
The trend fit (`polyfit/main.go`) and the linear algebra component
(`linalg/linalg.go`), and with them D-1 to D-4: the human answered
"recommended" to keeping "improve speed" to the matrix component only.

## Gate honesty
- The complexity gate measures Python only; this change is all Go, so the
  gate does not measure it. Keep the functions small by hand: one kernel
  per operation, the tiling and the band split in their own helpers.
- The reviewer's Hypothesis probing is Python and cannot call Go directly;
  the Go tests above, with seeded random inputs and a reference
  implementation, are the property tests for this change.
- A verified Dafny specification is self-consistent: it shows the
  algorithm (tiling, loop order, row bands) computes the same values as the
  naive definition, not that the Go code implements that algorithm. The Go
  tests against the reference are what tie the code to it.
- Speed is shown only live, by running the benchmarks on a real machine; the
  ratios depend on its caches and core count, and benchmark times are
  noisy, so run with `-count 5` (or more) and compare medians when a ratio
  is close to its target. The concurrent path's gain needs a machine with
  more than one core.
- `go test -race` shows the absence of races only on the interleavings the
  tests happen to run; the disjoint-bands property in the specification is
  what covers the rest.

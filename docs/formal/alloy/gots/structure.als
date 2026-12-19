module gots/structure

/*
 * Structural view: one snapshot (DESIGN.md section 4).
 * Every invariant is assumed; runs show valid snapshots exist, checks
 * show what the invariants entail.
 */

open gots/domain

fact AssumeInvariants { wellFormed }

------------------------------------------------------------------------
-- Validation
------------------------------------------------------------------------

-- @trace UC-7 UC-2 UC-3 "the demonstration's snapshot: a 4 x 3 matrix, its transpose and their 4 x 4 product"
run DemonstrationSnapshot {
  some disj m, t, p: liveMatrices |
    m.rows = 4 and m.cols = 3 and t.transposeOf = m and
    p.leftFactor = m and p.rightFactor = t
} for 3 but 1 steps expect 1

-- @trace UC-1 "a straight-line trend fitted to three observations"
run LineFitted {
  some f: fittedTrends | f.degree = 2 and f.series.observations = 3
} for 3 but 1 steps expect 1

-- @trace UC-4 "an empty matrix, with no rows or no columns, can exist"
run EmptyMatrixExists {
  some m: liveMatrices | m.rows = 0
} for 3 but 1 steps expect 1

------------------------------------------------------------------------
-- Verification
------------------------------------------------------------------------

-- @trace INV-2 INV-3 UC-1 "a matrix times its own transpose is square (the fit's normal matrix)"
check ProductWithOwnTransposeIsSquare {
  all p: Matrix | (some p.leftFactor and p.rightFactor.transposeOf = p.leftFactor)
    implies p.rows = p.cols
} for 5 but 1 steps expect 0

-- @trace INV-1 INV-3 "every product that exists has a non-negative shape"
check ProductShapeNonNegative {
  all p: liveMatrices | some p.leftFactor implies (p.rows >= 0 and p.cols >= 0)
} for 5 but 1 steps expect 0

-- @trace INV-5 R-6 "no fit has more coefficients than observations"
check NoFitBeyondItsSeries {
  no f: fittedTrends | f.degree > f.series.observations or f.degree < 1
} for 5 but 1 steps expect 0

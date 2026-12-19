module gots/domain

/*
 * GoTS: shared vocabulary (DESIGN.md section 4).
 *
 *   Matrix     = a matrix value: a fixed shape, and the matrix it was
 *                derived from when it is a transpose or a product
 *   TimeSeries = the observations a trend is fitted to (only their count)
 *   TrendFit   = one request to fit a polynomial trend to one series
 *   Program    = the running program: which matrices exist, which fits
 *                were produced
 *
 * Values (the numbers inside a matrix, the coefficients) are not modelled:
 * only shapes, counts and derivations are. Shapes and counts are small
 * levels; the demonstration's 4 x 3 matrix fits in the default range.
 *
 * No commands here.
 */

one sig Program {
  var live:   set Matrix,      -- matrices that exist (made by an action)
  var fitted: set TrendFit     -- fits that produced coefficients
}

sig Matrix {
  rows, cols: one Int,                 -- shape, fixed once made (R-4)
  var transposeOf: lone Matrix,        -- transpose of    0..* -- 0..1
  var leftFactor:  lone Matrix,        -- left factor of  0..* -- 0..1
  var rightFactor: lone Matrix         -- right factor of 0..* -- 0..1
}

sig TimeSeries {
  observations: one Int                -- number of observations
}

sig TrendFit {
  series: one TimeSeries,              -- fitted to 1 -- 0..*
  degree: one Int                      -- requested degree = number of coefficients (D-1)
}

fun liveMatrices : set Matrix { Program.live }
fun fittedTrends : set TrendFit { Program.fitted }
fun operands[m: Matrix] : set Matrix { m.transposeOf + m.leftFactor + m.rightFactor }
fun derivedFrom : Matrix -> Matrix { transposeOf + leftFactor + rightFactor }

------------------------------------------------------------------------
-- Configuration: data that never changes.
------------------------------------------------------------------------

fact Configuration {
  all s: TimeSeries | s.observations >= 0      -- a count is never negative
}

------------------------------------------------------------------------
-- State invariants (DESIGN.md "Invariants" table).
------------------------------------------------------------------------

-- INV-1 / R-3: every matrix that exists has non-negative rows and columns.
pred ShapesNonNegative {
  all m: liveMatrices | m.rows >= 0 and m.cols >= 0
}

-- INV-2 / R-2: a transpose has its source's rows as columns and columns as rows.
pred TransposeSwapsShape {
  all t: Matrix, s: t.transposeOf | t.rows = s.cols and t.cols = s.rows
}

-- INV-3 / R-1 R-2: a product has both factors, the left's columns equal
-- the right's rows, and it has the left's rows and the right's columns.
pred ProductShapesAgree {
  all p: Matrix | some p.leftFactor iff some p.rightFactor
  all p: Matrix, a: p.leftFactor, b: p.rightFactor |
    a.cols = b.rows and p.rows = a.rows and p.cols = b.cols
}

-- INV-4: a matrix is derived in at most one way, and only an existing
-- matrix is derived, from existing matrices.
pred DerivationsAreSound {
  all m: Matrix | not (some m.transposeOf and some m.leftFactor)
  all m: Matrix | some operands[m] implies (m in liveMatrices and operands[m] in liveMatrices)
}

-- INV-5 / R-6: a produced fit asked for at least one coefficient and no
-- more coefficients than its series has observations.
pred FitWithinBounds {
  all f: fittedTrends | f.degree >= 1 and f.degree <= f.series.observations
}

pred wellFormed {
  ShapesNonNegative
  TransposeSwapsShape
  ProductShapesAgree
  DerivationsAreSound
  FitWithinBounds
}

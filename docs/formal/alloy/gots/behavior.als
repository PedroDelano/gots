module gots/behavior

/*
 * Behavioural view (DESIGN.md sections 5 and 6).
 *
 *   create     UC-4  SD-1  New(rows, cols)
 *   transpose  UC-3  SD-1  transpose()        SD-2 transpose(design)
 *   multiply   UC-2  SD-1  multiply(right)    SD-2 multiply(...), alt [shapes agree]
 *   fitTrend   UC-1  SD-2  fit(observations, degree), alt [degree within bounds]
 *
 * Adjust values (UC-5), print (UC-6) and invert (SD-2) change no shape
 * and no derivation: they are the stutter step here.
 * Invariants are proved, not assumed (AlwaysWellFormed).
 */

open gots/domain

pred init {
  no live
  no fitted
  no transposeOf
  no leftFactor
  no rightFactor
}

pred unchangedLive    { live' = live }
pred unchangedFitted  { fitted' = fitted }
pred unchangedDerived {
  transposeOf' = transposeOf
  leftFactor'  = leftFactor
  rightFactor' = rightFactor
}

-- UC-4 Create Matrix / SD-1 New(rows, cols)
pred create[m: Matrix] {
  m not in liveMatrices
  m.rows >= 0 and m.cols >= 0                  -- ext. 1a: a negative size stops the program
  live' = live + Program -> m
  unchangedFitted and unchangedDerived
}

-- UC-3 Transpose Matrix / SD-1 transpose()
pred transpose[t, s: Matrix] {
  s in liveMatrices
  t not in liveMatrices
  t.rows = s.cols and t.cols = s.rows          -- the new matrix has the swapped shape
  live' = live + Program -> t
  transposeOf' = transposeOf + t -> s
  leftFactor' = leftFactor and rightFactor' = rightFactor
  unchangedFitted
}

-- UC-2 Multiply Matrices / SD-1 multiply(right)
pred multiply[p, a, b: Matrix] {
  a in liveMatrices
  b in liveMatrices
  p not in liveMatrices
  a.cols = b.rows                              -- ext. 2a: shapes disagree, refused
  p.rows = a.rows and p.cols = b.cols          -- the product's shape
  live' = live + Program -> p
  leftFactor'  = leftFactor  + p -> a
  rightFactor' = rightFactor + p -> b
  transposeOf' = transposeOf
  unchangedFitted
}

-- UC-1 Fit Polynomial Trend / SD-2 fit(observations, degree)
pred fitTrend[f: TrendFit] {
  f not in fittedTrends
  f.degree >= 1                                -- ext. 1a: fewer than one coefficient
  f.degree <= f.series.observations            -- ext. 1b: more coefficients than observations
  fitted' = fitted + Program -> f
  unchangedLive and unchangedDerived
}

pred stutter { unchangedLive and unchangedFitted and unchangedDerived }

fact Traces {
  init
  always (
    stutter
    or (some m: Matrix | create[m])
    or (some t, s: Matrix | transpose[t, s])
    or (some p, a, b: Matrix | multiply[p, a, b])
    or (some f: TrendFit | fitTrend[f])
  )
}

------------------------------------------------------------------------
-- Scenarios
------------------------------------------------------------------------

-- @trace UC-7 UC-4 UC-3 UC-2 SD-1 "the demonstration: create 4 x 3, transpose, multiply into 4 x 4"
run Demonstration {
  some disj m, t, p: Matrix |
    m.rows = 4 and m.cols = 3 and
    eventually (t.transposeOf = m and eventually (p.leftFactor = m and p.rightFactor = t))
} for 3 but 6 steps expect 1

-- @trace UC-1 SD-2 "a straight-line trend is fitted to three observations"
run FitLine {
  some f: TrendFit | f.degree = 2 and f.series.observations = 3 and eventually f in fittedTrends
} for 3 but 4 steps expect 1

-- @trace D-2 "as many coefficients as observations is accepted today (exact fit)"
run FitAsManyAsObservations {
  some f: TrendFit | f.degree = f.series.observations and eventually f in fittedTrends
} for 3 but 4 steps expect 1

-- @trace D-1 "one coefficient (a constant level) is accepted today"
run FitOneCoefficient {
  some f: TrendFit | f.degree = 1 and eventually f in fittedTrends
} for 3 but 4 steps expect 1

-- @trace UC-2 "vacuity guard: two existing matrices whose shapes disagree can coexist"
run MismatchedMatricesCoexist {
  some a, b: Matrix | eventually (a + b in liveMatrices and a.cols != b.rows)
} for 3 but 4 steps expect 1

------------------------------------------------------------------------
-- Safety
------------------------------------------------------------------------

-- @trace INV-1..INV-5 "every action preserves every invariant"
check AlwaysWellFormed {
  always wellFormed
} for 4 but 8 steps expect 0

-- @trace INV-1 R-3 "no matrix with a negative size ever exists" bite: create.2
check NoNegativeShape {
  always ShapesNonNegative
} for 4 but 6 steps expect 0

-- @trace INV-2 R-2 "a transpose always has the swapped shape" bite: transpose.3
check TransposeShape {
  always TransposeSwapsShape
} for 4 but 6 steps expect 0

-- @trace INV-3 R-1 UC-2 "only matrices whose shapes agree are ever multiplied" bite: multiply.4
check OnlyAgreeingShapesMultiplied {
  always all p: Matrix, a: p.leftFactor, b: p.rightFactor | a.cols = b.rows
} for 4 but 6 steps expect 0

-- @trace INV-5 R-6 UC-1 "no fit with fewer than one coefficient is produced" bite: fitTrend.2
check FitHasACoefficient {
  always all f: fittedTrends | f.degree >= 1
} for 4 but 6 steps expect 0

-- @trace INV-5 R-6 UC-1 "no fit with more coefficients than observations is produced" bite: fitTrend.3
check FitNotBeyondSeries {
  always all f: fittedTrends | f.degree <= f.series.observations
} for 4 but 6 steps expect 0

-- @trace INV-4 R-4 "no matrix is ever derived from itself, directly or indirectly"
check DerivationAcyclic {
  always no m: Matrix | m in m.^derivedFrom
} for 4 but 8 steps expect 0

-- @trace R-4 "an existing matrix is never removed and its derivation never changes"
check DerivationsAreStable {
  all m: Matrix | always (m in liveMatrices implies always (m in liveMatrices))
  all m, s: Matrix | always (s in operands[m] implies always s in operands[m])
} for 4 but 8 steps expect 0

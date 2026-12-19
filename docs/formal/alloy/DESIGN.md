# GoTS — Design

| Field | Value |
| --- | --- |
| Status | Draft |
| Version | 1 |
| Last verified commit | `8a70636` |

This document describes what GoTS does and guarantees: who uses it, the data
it works on, how it behaves, and the decisions behind it. GoTS is a Go
library for time series analysis and forecasting. Today it offers a matrix
component, a polynomial trend fit built on it, an empty placeholder for
linear algebra routines, and a small demonstration program. Every
requirement, use case, diagram, rule and decision has an ID (`R-n`, `UC-n`,
`SD-n`, `INV-n`, `D-n`) so the rest of the document can refer to it.

---

## 1. Glossary

| Term | Definition |
| --- | --- |
| Developer | A programmer who builds GoTS into their own Go program |
| Analyst | A developer who uses GoTS to study a time series |
| Terminal | The standard output where printed matrices and messages appear |
| Matrix | A rectangular table of real numbers with a shape; offered by the matrix component |
| Shape | A matrix's number of rows and number of columns; fixed once the matrix is made |
| Empty matrix | A matrix with no rows or no columns |
| Transpose | A new matrix whose rows are the columns of another matrix |
| Product | A new matrix made by multiplying a left factor by a right factor, row by column |
| Factor | One of the two matrices a product is made from: the left factor or the right factor |
| Scale | Multiply every value of a matrix, in place, by one number |
| Shift | Add one number to every value of a matrix, in place |
| Clear | Reset every value of a matrix, in place, to zero, keeping its shape |
| Time series | A sequence of observations taken at successive times; the n-th observation is at time n, starting at 1 |
| Observation | One measured value of a time series |
| Additive model | The view of a time series as the sum of a trend, a long-term cycle, a short-term cycle and random noise |
| Trend | The long-term, non-random part of a time series |
| Polynomial trend | A trend written as c1 + c2·t + c3·t² + …, with t the time |
| Degree | What the analyst asks for when fitting a trend: today, the number of coefficients returned (D-1) |
| Coefficient | One of the numbers c1, c2, … of a polynomial trend, lowest power first |
| Design matrix | The matrix with one row per observation and one column per coefficient, holding t⁰, t¹, t², … for each time t |
| Normal matrix | The design matrix's transpose multiplied by the design matrix; always square |
| Inverse | The matrix that, multiplied by a square matrix, gives the identity; the fit needs it and the product does not offer it today (D-4) |
| Least squares | Choosing the coefficients that make the sum of squared residuals smallest |
| Residual | An observation minus the trend's value at its time |
| Demonstration program | The program shipped with the library that shows the matrix component at work |
| Matrix component | The part of GoTS that offers matrices and their operations |
| Trend fitter | The part of GoTS that fits polynomial trends to time series |
| Linear algebra component | The part of GoTS meant to offer linear algebra routines such as the inverse; an empty placeholder today |

## 2. Context, goals, requirements

**Problem.** Analysing a time series means estimating its trend and cycles,
which needs matrix arithmetic and least-squares fitting; Go has no small,
dependency-free library for both.

**Goals.** A developer can build, transform and multiply matrices, and an
analyst can fit a polynomial trend to a time series by least squares, in a
style close to the well-known numerical libraries of other languages.

**Non-goals (today).** Cyclic components, forecasting beyond the trend,
residual analysis, reading or writing files, random matrices, matrix
inversion as a public operation (D-4).

| ID | Requirement | Type | Formalised as |
| --- | --- | --- | --- |
| R-1 | Two matrices are multiplied only when the left factor's columns equal the right factor's rows; otherwise the request is refused with an explanation and nothing is produced | Business rule | INV-3, UC-2 ext. 2a |
| R-2 | A product has the left factor's rows and the right factor's columns; a transpose has the source's columns as rows and rows as columns | Business rule | INV-2, INV-3 |
| R-3 | A new matrix has the requested non-negative rows and columns and holds only zeros | Business rule | INV-1, UC-4 |
| R-4 | Transposing and multiplying return a new matrix and leave their operands unchanged; scaling, shifting and clearing change values in place and never the shape | Business rule | INV-4, UC-2, UC-3, UC-5 |
| R-5 | A polynomial trend is fitted to a time series by least squares, with the observations at times 1, 2, …, n, and the coefficients are returned lowest power first | Functional | UC-1, D-1, D-4 |
| R-6 | A fit is refused when it asks for fewer than one coefficient or for more coefficients than there are observations | Business rule | INV-5, UC-1 ext. 1a, 1b, D-1, D-2 |
| R-7 | When the observations cannot determine the coefficients, the analyst is told so instead of the program stopping | Business rule | D-3 |

---

## 3. Use case model

```plantuml
@startuml
left to right direction
actor Developer
actor Analyst
actor Terminal
Analyst --|> Developer
rectangle "GoTS" {
  usecase "Fit Polynomial Trend" as UC1
  usecase "Multiply Matrices" as UC2
  usecase "Transpose Matrix" as UC3
  usecase "Create Matrix" as UC4
  usecase "Adjust Values" as UC5
  usecase "Print Matrix" as UC6
  usecase "Run Demonstration" as UC7
}
Analyst -- UC1
Developer -- UC2
Developer -- UC3
Developer -- UC4
Developer -- UC5
Developer -- UC6
Developer -- UC7
UC6 -- Terminal
UC7 -- Terminal
UC1 ..> UC3 : <<include>>
UC1 ..> UC2 : <<include>>
UC7 ..> UC4 : <<include>>
UC7 ..> UC5 : <<include>>
UC7 ..> UC3 : <<include>>
UC7 ..> UC2 : <<include>>
UC7 ..> UC6 : <<include>>
@enduml
```

| ID | Use case | Primary actor | Level | Sequence diagram | Actions | Guarantees |
| --- | --- | --- | --- | --- | --- | --- |
| UC-1 | Fit Polynomial Trend | Analyst | User goal | SD-2 | fit trend (invert: not modelled) | INV-5, D-1, D-2, D-3, D-4 |
| UC-2 | Multiply Matrices | Developer | User goal | SD-1, SD-2 | multiply | INV-3, INV-4 |
| UC-3 | Transpose Matrix | Developer | User goal | SD-1, SD-2 | transpose | INV-2, INV-4 |
| UC-4 | Create Matrix | Developer | Subfunction | SD-1 | create | INV-1 |
| UC-5 | Adjust Values | Developer | User goal | SD-1 | scale, shift, clear (values only, not modelled) | INV-4 |
| UC-6 | Print Matrix | Developer, Terminal | Subfunction | SD-1 | read-only, not modelled | — |
| UC-7 | Run Demonstration | Developer, Terminal | User goal | SD-1 | create, shift, transpose, multiply, print | INV-1..INV-4 |

### UC-1: Fit Polynomial Trend

```text
Scope:              GoTS, trend fitting
Level:              User goal
Primary actor:      Analyst
Stakeholders and interests:
  - Analyst: the coefficients of the polynomial trend that best fits the
    observations, lowest power first (R-5)
  - Analyst: a clear refusal, not a crash, when the request cannot be met (R-6, R-7)
Preconditions:      None
Minimal guarantees: No coefficients are returned for a refused request;
                    the observations are not changed
Success guarantees: As many coefficients as the degree asks for (D-1),
                    minimising the sum of squared residuals over times 1..n
Trigger:            Analyst asks for a trend of a given degree over a time series
Main success scenario:
  1. Analyst gives the observations and the degree.
  2. System verifies the degree asks for at least one coefficient and no
     more coefficients than there are observations.
  3. System builds the design matrix from the times 1..n.
  4. System transposes the design matrix and multiplies the transpose by
     the design matrix, giving the square normal matrix (include: Transpose
     Matrix, Multiply Matrices).
  5. System inverts the normal matrix.
  6. System multiplies the inverse by the transpose times the observations.
  7. System returns the coefficients, lowest power first.
Extensions:
  2a. The degree asks for fewer than one coefficient (R-6, INV-5, D-1):
      2a1. System refuses with an explanation; use case ends in failure.
  2b. The degree asks for more coefficients than there are observations
      (R-6, INV-5, D-2):
      2b1. System refuses with an explanation; use case ends in failure.
  5a. The normal matrix cannot be inverted (R-7, D-3):
      5a1. Today the program stops; use case ends in failure.
```

An empty time series is always refused by 2b. Today the fit cannot be run at
all: it was written for an earlier form of the matrix component, and the
inverse step 5 needs is not offered by the product (D-4).

### UC-2: Multiply Matrices

```text
Scope:              GoTS, matrix component
Level:              User goal
Primary actor:      Developer
Stakeholders and interests:
  - Developer: the row-by-column product, or a clear refusal when the
    shapes do not fit (R-1, R-2)
Preconditions:      Both factors exist (include: Create Matrix, or another operation)
Minimal guarantees: Neither factor changes (R-4)
Success guarantees: A new matrix with the left factor's rows and the right
                    factor's columns holds the product (INV-3)
Trigger:            Developer asks for the product of a left and a right factor
Main success scenario:
  1. Developer gives the left factor and the right factor.
  2. System verifies the left factor's columns equal the right factor's rows.
  3. System makes a new zero matrix with the left's rows and the right's columns.
  4. System fills each value with the sum of a left row times a right column.
  5. System returns the product.
Extensions:
  2a. The left factor's columns differ from the right factor's rows (R-1):
      2a1. System returns an explanation and an empty result; use case ends in failure.
```

### UC-3: Transpose Matrix

```text
Scope:              GoTS, matrix component
Level:              User goal
Primary actor:      Developer
Stakeholders and interests:
  - Developer: the transpose, without disturbing the source (R-2, R-4)
Preconditions:      The source matrix exists
Minimal guarantees: The source does not change
Success guarantees: A new matrix whose value at row j, column i is the
                    source's value at row i, column j (INV-2)
Trigger:            Developer asks for a matrix's transpose
Main success scenario:
  1. Developer gives the source matrix.
  2. System makes a new zero matrix with the source's columns as rows and rows as columns.
  3. System copies each value across the diagonal.
  4. System returns the transpose.
Extensions:
  None: every matrix, an empty one included, has a transpose.
```

### UC-4: Create Matrix

```text
Scope:              GoTS, matrix component
Level:              Subfunction
Primary actor:      Developer
Stakeholders and interests:
  - Developer: a matrix of the asked shape, all zeros (R-3)
Preconditions:      None
Minimal guarantees: No matrix with a negative size exists (INV-1)
Success guarantees: A matrix of the given rows and columns holding only zeros
Trigger:            Developer asks for a matrix of a given shape
Main success scenario:
  1. Developer gives the number of rows and columns.
  2. System makes the matrix and fills it with zeros.
  3. System returns the matrix.
Extensions:
  1a. A size is negative (R-3):
      1a1. The program stops; use case ends in failure.
  1b. A size is zero:
      1b1. System returns an empty matrix; use case ends in success.
```

### UC-5: Adjust Values

```text
Scope:              GoTS, matrix component
Level:              User goal
Primary actor:      Developer
Stakeholders and interests:
  - Developer: change every value at once without making a new matrix (R-4)
Preconditions:      The matrix exists
Minimal guarantees: The shape does not change
Success guarantees: Every value is scaled, shifted or zero, as asked
Trigger:            Developer asks to scale, shift or clear a matrix
Main success scenario:
  1. Developer gives the matrix and, to scale or shift, a number.
  2. System multiplies every value by the number, adds the number to every
     value, or sets every value to zero.
  3. The developer's matrix now holds the new values.
Extensions:
  None: every request succeeds; an empty matrix stays empty.
```

### UC-7: Run Demonstration

```text
Scope:              GoTS, demonstration program
Level:              User goal
Primary actor:      Developer
Stakeholders and interests:
  - Developer: see the matrix component work end to end
Preconditions:      None
Minimal guarantees: Nothing outside the terminal is changed
Success guarantees: The terminal shows a greeting, a 4 x 3 matrix of tens,
                    its 3 x 4 transpose, and their 4 x 4 product, every value 300
Trigger:            Developer starts the demonstration program
Main success scenario:
  1. System greets the developer on the terminal.
  2. System creates a 4 x 3 matrix and shifts every value by 10 (include:
     Create Matrix, Adjust Values).
  3. System prints the matrix (include: Print Matrix).
  4. System transposes it and prints the transpose (include: Transpose Matrix).
  5. System multiplies the matrix by its transpose and prints the product
     (include: Multiply Matrices).
Extensions:
  None: the shapes in step 5 always agree.
```

---

## 4. Data model

```mermaid
classDiagram
  class Matrix {
    +Count rows
    +Count columns
    +List~Number~ values
  }
  class TimeSeries {
    +List~Number~ observations
  }
  class TrendFit {
    +Count degree
    +List~Number~ coefficients
  }
  Matrix "0..*" -- "0..1" Matrix : transpose of
  Matrix "0..*" -- "0..1" Matrix : left factor of
  Matrix "0..*" -- "0..1" Matrix : right factor of
  TimeSeries "1" -- "0..*" TrendFit : fitted to
```

Read the matrix associations from the derived matrix: a transpose is the
transpose of exactly one source, and a source may have any number of
transposes; a product has exactly one left factor and one right factor, and
a matrix may be a factor of any number of products. A matrix made directly
is derived from nothing. A trend fit belongs to the one time series it was
fitted to. Nothing is stored: every matrix and fit lives in the developer's
program.

### Invariants

These hold in every state the library can reach.

| ID | Rule | Requirement |
| --- | --- | --- |
| INV-1 | Every matrix has non-negative rows and columns | R-3 |
| INV-2 | A transpose has its source's columns as rows and its source's rows as columns | R-2 |
| INV-3 | A product has both factors; the left factor's columns equal the right factor's rows; the product has the left's rows and the right's columns | R-1, R-2 |
| INV-4 | A matrix is a transpose or a product, never both; only existing matrices are derived, and only from existing matrices | R-4 |
| INV-5 | A produced fit asked for at least one coefficient and for no more coefficients than its series has observations | R-6 |

Configuration rules, true for data that never changes: a matrix's shape never
changes once made; a time series has a non-negative number of observations;
times run 1, 2, …, n.

---

## 5. Behaviour

### Actions

Each action has a guard (when it may happen) and an effect (what changes).
Everything not mentioned stays the same.

| Action | Use case / message | Guard | Effect |
| --- | --- | --- | --- |
| create | UC-4 / SD-1 `New(4, 3)` | Rows and columns not negative (else the program stops) | A new zero matrix of that shape exists |
| scale | UC-5 | None | Every value multiplied by the number; shape unchanged |
| shift | UC-5 / SD-1 `shift(10)` | None | The number added to every value; shape unchanged |
| clear | UC-5 | None | Every value zero; shape unchanged |
| transpose | UC-3 / SD-1 `transpose()`, SD-2 `transpose(design)` | Source exists | A new matrix with the swapped shape exists, the transpose of the source |
| multiply | UC-2 / SD-1 `multiply(transpose)`, SD-2 `multiply(...)` | Both factors exist; left's columns equal right's rows (else refused, UC-2 ext. 2a) | A new matrix with the left's rows and the right's columns exists, the product of the two |
| print | UC-6 / SD-1 `print()` | None | Values shown on the terminal, row by row, four decimals; nothing changes |
| greet | UC-7 / SD-1 `start`, `greeting` | None | A greeting shown on the terminal; nothing changes. Not modelled |
| build design matrix | UC-1 / SD-2 `build design matrix` | The fit's guard held | A matrix of one row per observation and one column per coefficient, holding the powers of each time. Not modelled beyond the fit |
| fit trend | UC-1 / SD-2 `fit(observations, degree)` | At least one coefficient asked; no more coefficients than observations (else refused, UC-1 ext. 2a, 2b) | The coefficients are returned |
| invert | UC-1 / SD-2 `invert(normal)` | Not offered today (D-4); not modelled | — |

### SD-1: Run Demonstration (UC-7, UC-4, UC-5, UC-3, UC-2, UC-6)

```mermaid
sequenceDiagram
  actor Dev as Developer
  participant Demo as :DemonstrationProgram
  participant M as :Matrix
  actor Term as Terminal
  Dev->>+Demo: start
  Demo-)Term: greeting
  Demo->>+M: New(4, 3)
  M-->>-Demo: 4 x 3 zero matrix
  Demo->>M: shift(10)
  Demo->>M: print()
  M-)Term: 4 x 3 matrix of tens
  Demo->>+M: transpose()
  create participant T as :Matrix
  M-->>T: «create» 3 x 4
  M-->>-Demo: transpose
  Demo->>T: print()
  T-)Term: 3 x 4 matrix of tens
  Demo->>+M: multiply(transpose)
  alt left columns equal right rows
    create participant P as :Matrix
    M-->>P: «create» 4 x 4
    M-->>Demo: product
  else otherwise
    M-->>Demo: refused(explanation)
  end
  deactivate M
  Note right of P: {INV-3}
  Demo->>P: print()
  P-)Term: 4 x 4 matrix of 300s
  Demo-->>-Dev: finished
```

### SD-2: Fit Polynomial Trend (UC-1)

```mermaid
sequenceDiagram
  actor An as Analyst
  participant Fit as :TrendFitter
  participant Mx as :MatrixComponent
  participant LA as :LinearAlgebra
  An->>+Fit: fit(observations, degree)
  alt at least one coefficient and no more than the observations
    Fit->>Fit: build design matrix for times 1..n
    Fit->>+Mx: transpose(design)
    Mx-->>-Fit: transposed design
    Fit->>+Mx: multiply(transposed design, design)
    Mx-->>-Fit: normal matrix (square)
    Fit->>+LA: invert(normal)
    LA-->>-Fit: inverse
    Fit->>+Mx: multiply(transposed design, observations)
    Mx-->>-Fit: weighted observations
    Fit->>+Mx: multiply(inverse, weighted observations)
    Mx-->>-Fit: coefficients
    Fit-->>An: coefficients, lowest power first
  else otherwise
    Fit-->>An: refused(explanation)
  end
  deactivate Fit
```

The inverse is drawn where the fit needs it; the linear algebra component
that should offer it is an empty placeholder today (D-4). When the normal
matrix cannot be inverted, the program stops today (D-3).

### Lifecycles

No entity has a status: a matrix or a fit exists from the moment it is made,
and its shape and derivation never change afterwards.

---

## 6. Guarantees

**Always possible.** Every use case path can happen: the demonstration's
4 x 3 matrix, its transpose and their 4 x 4 product; a straight-line trend
fitted to three observations; a fit with one coefficient; a fit with as many
coefficients as observations; an empty matrix; two matrices whose shapes
disagree existing side by side.

**Always true.** Every invariant above holds after every action. No matrix
with a negative size exists. A transpose always has the swapped shape. Only
matrices whose shapes agree are ever multiplied. A matrix times its own
transpose is square, so the fit's normal matrix is always square. No matrix
is derived from itself, directly or through others. A matrix, once made,
keeps its shape and its derivation. No fit is produced with fewer than one
coefficient or more coefficients than observations.

**Known gaps.** Each has a decision below; the owner has deferred D-1 to
D-4, and the design describes today's behaviour until they are settled.

- What "degree" means, and the smallest accepted, is undecided: today it is
  the number of coefficients and one is accepted, while the refusal message
  says it must exceed one (D-1).
- Whether as many coefficients as observations is accepted is undecided:
  today it is, while the refusal message says fewer (D-2).
- When the normal matrix cannot be inverted the program stops instead of
  telling the analyst (D-3).
- The trend fit cannot be run today: it was written for an earlier form of
  the matrix component, the current matrix component offers no way to put
  observations into a matrix or read coefficients out of one, and no inverse
  is offered (D-4).
- A negative matrix size stops the program instead of being refused (UC-4
  ext. 1a).

**Limits.** These guarantees were checked for every configuration of up to
a few matrices, series and fits, and up to eight steps. Shapes and counts
are small whole numbers; the values inside matrices and the coefficients are
not part of the check, so numerical accuracy is outside it.

---

## 7. Decision log

| ID | Date | Decision | Why | Status |
| --- | --- | --- | --- | --- |
| D-1 | 2026-12-19 | What the fit's "degree" means: the number of coefficients returned, or the highest power; and the smallest degree accepted | The code accepts degree 1 and returns that many coefficients, but its refusal says the degree "must be > 1" | Open, deferred by the owner |
| D-2 | 2026-12-19 | Whether a fit may ask for as many coefficients as there are observations (an exact fit through every point) | The code accepts it; its refusal says the degree must be less than the number of observations | Open, deferred by the owner |
| D-3 | 2026-12-19 | What happens when the normal matrix cannot be inverted | The fit is meant to report problems to the analyst, but today the program stops | Open, deferred by the owner |
| D-4 | 2026-12-19 | Whether the trend fit stays part of the product, rebuilt on the current matrix component with an inverse offered by the linear algebra component | The fit no longer builds against the current matrix component, and the inverse it relied on was removed when the linear algebra placeholder was added | Open, deferred by the owner |

### Open decisions deferred by the owner

On 2026-12-19 the owner chose not to decide D-1 to D-4 yet. Until each is
settled, this design describes the product as the code behaves today, shown
below beside the recommended answer. Nothing may be built on the
recommendation alone: a change that touches one of these points waits for
the owner's decision.

| ID | Today | Recommended |
| --- | --- | --- |
| D-1 | The degree is the number of coefficients returned: degree 1 fits a constant, degree 2 a straight line. Degree 1 is the smallest accepted, although the refusal says the degree must exceed 1 | Use the usual meaning, the highest power: degree d returns d + 1 coefficients, degree 1 is a straight line. Accept degree 0 and above, and make the refusal state the real rule |
| D-2 | A fit asking for as many coefficients as there are observations is accepted, although the refusal says the degree must be less than the number of observations | Keep accepting it, and make the refusal state the real rule |
| D-3 | When the normal matrix cannot be inverted, the program stops | Return an explanation to the analyst instead, as the fit already does for a refused degree (R-7) |
| D-4 | The trend fit does not build: it calls matrix operations that were replaced, the current matrix component offers no way to put observations into a matrix or read values out of one, and no inverse is offered; the linear algebra component is an empty placeholder | Keep the fit in the product: rebuild it on the current matrix component, add a way to build a matrix from values and read them back, and offer the inverse from the linear algebra component, for square matrices only, refusing a matrix that cannot be inverted |

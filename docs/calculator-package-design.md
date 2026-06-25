# ADR-001: Calculator Package Design

## Decision

Create an `internal/calculator` package that exports a concrete `Calc` struct with arithmetic methods. The `Calculator` interface is defined at the consumer site, not in the package itself.

## Context

The project currently has an inline `add` function in `main.go` using `int`. We need:

- A reusable calculator supporting add, subtract, multiply, divide
- Division by zero must return an error (not panic, not `+Inf`/`NaN`)
- The package should be easy to test and mock at the consumer level

This is an internal component — it is not published as a library for external consumers.

## Options Considered

### Option 1 — Exported functions only (no types, no interface)

```go
package calculator

func Add(a, b float64) float64
func Subtract(a, b float64) float64
func Multiply(a, b float64) float64
func Divide(a, b float64) (float64, error)
```

**Pros:** Simplest possible; no ceremony; directly callable.

**Cons:** Cannot mock or swap implementations; no dependency injection; embedding via function values is awkward.

**Verdict:** Rejected — testability and DI are important even in small projects.

### Option 2 — Interface in the package, struct in the same package

```go
package calculator

type Calculator interface { ... }
type calc struct{ ... }
func New() Calculator
```

**Pros:** Familiar pattern; single import to use the interface.

**Cons:** Violates Go idiom: "interfaces belong to consumers, not implementors." Forces consumer to import the package for the interface definition, coupling the interface to a single implementation.

**Verdict:** Rejected — creates premature abstraction and import coupling.

### Option 3 — Concrete struct + sentinel error (interface at consumer site) ← **CHOSEN**

```go
package calculator

type Calc struct{}
var ErrDivisionByZero error
```

Consumer defines:

```go
type Calculator interface {
    Add(a, b float64) float64
    Subtract(a, b float64) float64
    Multiply(a, b float64) float64
    Divide(a, b float64) (float64, error)
}
```

**Pros:** Follows Go conventions; consumer controls the contract; easy to mock; no import coupling; zero-value `Calc` is usable without constructor.

**Cons:** Consumer must define the interface themselves (15 lines of boilerplate once).

**Verdict:** Chosen — best balance of testability, simplicity, and Go idioms.

### Option 4 — Single-method `Operator` interface with operation enum

```go
type Op int
const (
    Add Op = iota
    Subtract
    Multiply
    Divide
)
type Operator interface {
    Operate(op Op, a, b float64) (float64, error)
}
```

**Pros:** Highly composable; single method to implement.

**Cons:** Loses type-level discoverability; callers must know the enum values; over-engineered for 4 operations.

**Verdict:** Rejected — over-abstraction for the current scope.

## Chosen Approach

### Package structure

```
internal/
  calculator/
    calculator.go         // Calc struct, arithmetic methods, ErrDivisionByZero
    calculator_test.go    // Table-driven tests
```

### Data type

Use `float64` as the numeric type for all operations. Rationale:

- `int` division truncates and cannot represent fractional results
- `float64` is the standard floating-point type in Go
- If exact rational arithmetic is needed later, a new type (`Rat`) can be added alongside

### Errors

Division by zero returns a sentinel error.

```go
var ErrDivisionByZero = errors.New("calculator: division by zero")
```

Callers use `errors.Is(err, calculator.ErrDivisionByZero)` to detect this case.

### Zero-value design

`Calc` is a zero-field struct. The zero value is immediately usable — no constructor needed.

```go
var c calculator.Calc
result := c.Add(2, 3) // 5
```

### Interface sketch (consumer-defined)

The consumer (e.g., `main.go` or a service layer) defines the interface:

```go
// calculator.go — consumer site
type Calculator interface {
    Add(a, b float64) float64
    Subtract(a, b float64) float64
    Multiply(a, b float64) float64
    Divide(a, b float64) (float64, error)
}
```

This interface has 4 methods, which slightly exceeds the Go convention of 1–3 methods per interface. However, the operations form a cohesive domain (arithmetic), and splitting into `Adder`, `Subtracter`, etc. would be over-engineering. The 4 methods are accepted as a pragmatic exception.

### Method signatures

```go
type Calc struct{}

func (c *Calc) Add(a, b float64) float64
func (c *Calc) Subtract(a, b float64) float64
func (c *Calc) Multiply(a, b float64) float64
func (c *Calc) Divide(a, b float64) (float64, error)
```

- Pointer receiver (`*Calc`) for consistency — even though the struct has no fields, this allows future state to be added (e.g., operation counters, precision settings) without breaking the signature contract.
- `Divide` returns two values: result and error. This is the idiomatic Go approach for fallible operations.

### Compile-time interface check

In the consumer package, add a compile-time check:

```go
var _ Calculator = (*calculator.Calc)(nil)
```

This ensures `*Calc` satisfies `Calculator` at build time, catching signature drift immediately.

### Test strategy

The `calculator_test.go` should use table-driven tests. The test file is co-located with the implementation per Go conventions.

```go
func TestCalc_Divide(t *testing.T) {
    tests := []struct {
        name     string
        a, b     float64
        expected float64
        wantErr  bool
    }{
        {name: "positive division", a: 10, b: 2, expected: 5, wantErr: false},
        {name: "division by zero",  a: 10, b: 0, expected: 0, wantErr: true},
    }
    // ...
}
```

## Risks and Constraints

| Risk | Mitigation |
|------|------------|
| `float64` division produces `+Inf`/`-Inf`/`NaN` for edge cases beyond zero (e.g., `0.0/0.0`) | Document that the calculator only checks for explicit zero divisor; IEEE 754 edge cases are caller's responsibility |
| 4-method interface is larger than Go's 1-3 method guideline | Accepted as pragmatic — the domain is cohesive; splitting would hurt readability |
| No constructor means no validation at creation time | `Calc` has no internal state to validate; zero-value is safe |
| Consumer must define the interface | Minor boilerplate (~15 lines) once per consumer; provides decoupling and mockability |

## Migration Path

1. Create `internal/calculator/calculator.go` with the `Calc` struct and methods
2. Create `internal/calculator/calculator_test.go` with tests
3. Update `main.go` to define the `Calculator` interface and use the concrete `Calc`
4. Remove the inline `add` function from `main.go`

## Future Considerations

- **Precision:** If financial arithmetic is needed, add a `Rat` type using `math/big.Rat` alongside `Calc`
- **Operation history:** Add an `Operation` struct and a `History` field/method to `Calc`
- **Expression evaluation:** A separate `parser` package could parse `"2 + 3"` strings into calculator calls
- **Generic constraint:** If multiple number types are needed, refactor to use Go generics with a `Number` constraint

---

*Status: Approved — ready for Author-Librarian to write the `.feature` spec.*

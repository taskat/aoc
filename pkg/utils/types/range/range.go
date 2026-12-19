package rangetype

import (
	"fmt"

	"github.com/taskat/aoc/pkg/utils/types/infint"
)

// Range represents a generic range type. It contains a start and end value.
// The start is inclusive, and the end is exclusive.
type Range struct {
	start infint.InfInt
	end   infint.InfInt
}

// New creates a new Range instance. If end is less than start, it panics.
func New(start, end int) Range {
	return NewFromInfInts(infint.NewInt(start), infint.NewInt(end))
}

// NewAllInclusive creates a new Range instance that includes both start and end.
func NewAllInclusive(start, end int) Range {
	return New(start, end+1)
}

// NewAllExclusive creates a new Range instance that excludes both start and end.
func NewAllExclusive(start, end int) Range {
	return New(start+1, end)
}

// NewFromNegInf creates a new Range instance that runs from negative infinity
func NewFromNegInf(end int) Range {
	return Range{start: infint.NewInf(-1), end: infint.NewInt(end)}
}

// NewFromInfInts creates a new Range instance from the given infints
// If end is less than start, it panics.
func NewFromInfInts(start, end infint.InfInt) Range {
	if end.Lte(start) {
		panic("end must be greater than to start")
	}
	return Range{start: start, end: end}
}

// NewToPosInf creates a new Range instance that runs to positive infinity
func NewToPosInf(start int) Range {
	return Range{start: infint.NewInt(start), end: infint.NewInf(1)}
}

// NewInfinity creates a new Range instance that runs from negative infinity
// to positive infinity
func NewInfinity() Range {
	return Range{start: infint.NewInf(-1), end: infint.NewInf(1)}
}

// Contains checks if a value is within the range.
func (r Range) Contains(value int) bool {
	infIntV := infint.NewInt(value)
	return r.start.Lte(infIntV) && r.end.Greater(infIntV)
}

// End returns the end limit of the range
func (r Range) End() infint.InfInt {
	return r.end
}

// Length returns the length of the range.
func (r Range) Length() int {
	return r.end.Sub(r.start).ToInt()
}

// Merge merges the other range into the current range if they overlap or are adjacent.
// It returns true if the merge was successful, false otherwise.
func (r *Range) Merge(other Range) bool {
	if !r.Overlaps(other) && r.end != other.start && other.end != r.start {
		return false
	}
	if r.start.Greater(other.start) {
		r.start = other.start
	}
	if r.end.Less(other.end) {
		r.end = other.end
	}
	return true
}

// Negate returns a new Range that limits are negated
func (r Range) Negate() Range {
	negOne := infint.NewInt(-1)
	one := infint.NewInt(1)
	newStart := r.end.Multiply(negOne).Add(one)
	newEnd := r.start.Multiply(negOne).Add(one)
	return NewFromInfInts(newStart, newEnd)
}

// Overlaps checks if two ranges overlap.
func (r Range) Overlaps(other Range) bool {
	return r.start.Less(other.end) && other.start.Less(r.end)
}

// SampleValue returns a sample value from the range
// It returns start if it is finite, or end if it is finite
// If both limits are infinite, it returns 0
func (r Range) SampleValue() int {
	if r.start.IsFinite() {
		return r.start.ToInt()
	}
	if r.end.IsFinite() {
		return r.end.ToInt() - 1
	}
	return 0
}

// Scale returns a new range that limits are scaled by n
// Scaling with 0 or negative number will panic
func (r Range) Scale(n int) Range {
	if n <= 0 {
		panic("cannot scale by non-positive number")
	}
	iin := infint.NewInt(n)
	newRange := Range{}
	newRange.start = r.start.Multiply(iin)
	newRange.end = r.end.Multiply(iin)
	return newRange
}

// Shift returns a new Range that limits are shifted with n
func (r Range) Shift(n int) Range {
	iin := infint.NewInt(n)
	newRange := Range{}
	newRange.start = r.start.Add(iin)
	newRange.end = r.end.Add(iin)
	return newRange
}

// Start returns the start limit of the range
func (r Range) Start() infint.InfInt {
	return r.start
}

// String returns a string representation of the range.
func (r Range) String() string {
	return fmt.Sprintf("[%s, %s)", r.start.String(), r.end.String())
}

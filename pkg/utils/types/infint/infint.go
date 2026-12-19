package infint

import "fmt"

// InfInt is an integer type with additional infinity handling
type InfInt struct {
	n          int
	isInfinity bool
}

// NewInt returns an InfInt with the given value
func NewInt(n int) InfInt {
	return InfInt{n: n}
}

// NewInf returns a new InfInt which is a signed infinity.
// 0 counts as a positive
func NewInf(sign int) InfInt {
	switch {
	case sign < 0:
		sign = -1
	case sign >= 0:
		sign = 1
	}
	return InfInt{n: sign, isInfinity: true}
}

// Add returns a new InfInt which is a result of adding other to i
// Adding positive and negative infinities together will panic
func (i InfInt) Add(other InfInt) InfInt {
	if i.isInfinity && other.isInfinity {
		if i.n*other.n < 0 {
			panic("Cannot add positive and negative infinities")
		}
		return i
	}
	if i.isInfinity {
		return i
	}
	if other.isInfinity {
		return other
	}
	return NewInt(i.n + other.n)
}

// Equals returns true if i and other are the same. Same signed
// infinites count as equals
func (i InfInt) Equals(other InfInt) bool {
	return i == other
}

// Greater returns true if i is greater than other. Same signed infinities
// are not greater then each other
func (i InfInt) Greater(other InfInt) bool {
	if i.IsPosInf() && other.IsNegInf() {
		return true
	}
	if i.IsPosInf() && other.IsFinite() {
		return true
	}
	if i.IsFinite() && other.IsNegInf() {
		return true
	}
	if i.IsFinite() && other.IsFinite() {
		return i.n > other.n
	}
	return false
}

// Gte return true if i is greater than or equals than other
func (i InfInt) Gte(other InfInt) bool {
	return i.Greater(other) || i.Equals(other)
}

// IsFinite returns true if i is finite
func (i InfInt) IsFinite() bool {
	return !i.isInfinity
}

// IsInf returns true if i is infinite
func (i InfInt) IsInf() bool {
	return i.isInfinity
}

// IsNegInf returns true if i is negative infinity
func (i InfInt) IsNegInf() bool {
	return i.isInfinity && i.n == -1
}

// IsPosInf returns true if i is positive infinity
func (i InfInt) IsPosInf() bool {
	return i.isInfinity && i.n == 1
}

// Less returns true if i is less than other. Same signed infinities
// are not less then each other
func (i InfInt) Less(other InfInt) bool {
	if i.IsNegInf() && other.IsPosInf() {
		return true
	}
	if i.IsNegInf() && other.IsFinite() {
		return true
	}
	if i.IsFinite() && other.IsPosInf() {
		return true
	}
	if i.IsFinite() && other.IsFinite() {
		return i.n < other.n
	}
	return false
}

// Lte return true if i is less than or equals than other
func (i InfInt) Lte(other InfInt) bool {
	return i.Less(other) || i.Equals(other)
}

// Multiply returns a new infInt which is the result of i* other
// Multiplying an infinity with 0 will panic
func (i InfInt) Multiply(other InfInt) InfInt {
	if (i.n == 0 && other.isInfinity) || (i.isInfinity && other.n == 0) {
		panic("Cannot multiply infinity with 0")
	}
	newN := i.n * other.n
	if i.isInfinity || other.isInfinity {
		return NewInf(newN)
	}
	return NewInt(newN)
}

// String returns a string representation of the InfInt object
func (i InfInt) String() string {
	if !i.isInfinity {
		return fmt.Sprint(i.n)
	}
	if i.n < 0 {
		return "-inf"
	}
	return "+inf"
}

// Sub return a new InfInt which is a result of subtracting other
// from i. Subtracting two same signed infinities will panic
func (i InfInt) Sub(other InfInt) InfInt {
	if i.isInfinity && other.isInfinity {
		if i.n*other.n > 0 {
			panic("Cannot subtract same signed infinities")
		}
		return i
	}
	if i.isInfinity {
		return i
	}
	if other.isInfinity {
		return NewInf(other.n * -1)
	}
	return NewInt(i.n - other.n)
}

// ToInt return the int representation of the InfInt.
// It panics if infint is infinity
func (i InfInt) ToInt() int {
	if i.isInfinity {
		panic("Cannot convert inifinity to int")
	}
	return i.n
}

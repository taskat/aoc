package infint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewInt(t *testing.T) {
	assert.Equal(t, InfInt{n: 3}, NewInt(3))
}

func TestNewInf(t *testing.T) {
	testcases := []struct {
		name     string
		sign     int
		expected InfInt
	}{
		{"positive", 1, InfInt{n: 1, isInfinity: true}},
		{"negative", -1, InfInt{n: -1, isInfinity: true}},
		{"zero", 0, InfInt{n: 1, isInfinity: true}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := NewInf(tc.sign)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestAdd(t *testing.T) {
	testcases := []struct {
		name     string
		infInt   InfInt
		other    InfInt
		expected InfInt
	}{
		{"both positive infs", NewInf(1), NewInf(1), NewInf(1)},
		{"both negative infs", NewInf(-1), NewInf(-1), NewInf(-1)},
		{"posinf + num", NewInf(1), NewInt(2), NewInf(1)},
		{"num + posInf", NewInt(2), NewInf(1), NewInf(1)},
		{"neginf + num", NewInf(-1), NewInt(2), NewInf(-1)},
		{"num + negInf", NewInt(2), NewInf(-1), NewInf(-1)},
		{"both num", NewInt(2), NewInt(3), NewInt(5)},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.infInt.Add(tc.other)
			assert.Equal(t, tc.expected, actual)
		})
	}
	// test for panic
	i := NewInf(-1)
	other := NewInf(1)
	assert.Panics(t, func() { i.Add(other) })
}

func TestEquals(t *testing.T) {
	testcases := []struct {
		name     string
		a        InfInt
		b        InfInt
		expected bool
	}{
		{"same finite", InfInt{n: 5}, InfInt{n: 5}, true},
		{"different finite", InfInt{n: 5}, InfInt{n: 6}, false},
		{"zero and zero", InfInt{n: 0}, InfInt{n: 0}, true},
		{"positive inf and positive inf", InfInt{n: 1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, true},
		{"negative inf and negative inf", InfInt{n: -1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, true},
		{"positive inf and negative inf", InfInt{n: 1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, false},
		{"positive inf and finite", InfInt{n: 1, isInfinity: true}, InfInt{n: 1}, false},
		{"finite and negative inf", InfInt{n: -1}, InfInt{n: -1, isInfinity: true}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.a.Equals(tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestGreater(t *testing.T) {
	testcases := []struct {
		name     string
		a        InfInt
		b        InfInt
		expected bool
	}{
		{"finite greater than finite", InfInt{n: 5}, InfInt{n: 3}, true},
		{"finite less than finite", InfInt{n: 3}, InfInt{n: 5}, false},
		{"equal finite", InfInt{n: 5}, InfInt{n: 5}, false},
		{"zero greater than negative finite", InfInt{n: 0}, InfInt{n: -1}, true},
		{"positive inf greater than finite", InfInt{n: 1, isInfinity: true}, InfInt{n: 5}, true},
		{"finite not greater than positive inf", InfInt{n: 5}, InfInt{n: 1, isInfinity: true}, false},
		{"finite greater than negative inf", InfInt{n: 5}, InfInt{n: -1, isInfinity: true}, true},
		{"negative inf not greater than finite", InfInt{n: -1, isInfinity: true}, InfInt{n: 5}, false},
		{"positive inf greater than negative inf", InfInt{n: 1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, true},
		{"negative inf not greater than positive inf", InfInt{n: -1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, false},
		{"positive inf not greater than positive inf", InfInt{n: 1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, false},
		{"negative inf not greater than negative inf", InfInt{n: -1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.a.Greater(tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestGte(t *testing.T) {
	testcases := []struct {
		name     string
		a        InfInt
		b        InfInt
		expected bool
	}{
		{"finite greater than finite", InfInt{n: 5}, InfInt{n: 3}, true},
		{"finite less than finite", InfInt{n: 3}, InfInt{n: 5}, false},
		{"equal finite", InfInt{n: 5}, InfInt{n: 5}, true},
		{"zero and zero", InfInt{n: 0}, InfInt{n: 0}, true},
		{"positive inf greater than finite", InfInt{n: 1, isInfinity: true}, InfInt{n: 5}, true},
		{"finite not greater than positive inf", InfInt{n: 5}, InfInt{n: 1, isInfinity: true}, false},
		{"finite greater than negative inf", InfInt{n: 5}, InfInt{n: -1, isInfinity: true}, true},
		{"negative inf not greater than finite", InfInt{n: -1, isInfinity: true}, InfInt{n: 5}, false},
		{"positive inf greater than negative inf", InfInt{n: 1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, true},
		{"negative inf not greater than positive inf", InfInt{n: -1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, false},
		{"positive inf equal to positive inf", InfInt{n: 1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, true},
		{"negative inf equal to negative inf", InfInt{n: -1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.a.Gte(tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestIsFinite(t *testing.T) {
	testcases := []struct {
		name     string
		input    InfInt
		expected bool
	}{
		{"positive finite", InfInt{n: 5}, true},
		{"negative finite", InfInt{n: -5}, true},
		{"zero", InfInt{n: 0}, true},
		{"positive infinity", InfInt{n: 1, isInfinity: true}, false},
		{"negative infinity", InfInt{n: -1, isInfinity: true}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.input.IsFinite()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestIsInf(t *testing.T) {
	testcases := []struct {
		name     string
		input    InfInt
		expected bool
	}{
		{"positive infinity", InfInt{n: 1, isInfinity: true}, true},
		{"negative infinity", InfInt{n: -1, isInfinity: true}, true},
		{"positive finite", InfInt{n: 5}, false},
		{"negative finite", InfInt{n: -5}, false},
		{"zero", InfInt{n: 0}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.input.IsInf()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNegInf(t *testing.T) {
	testcases := []struct {
		name     string
		input    InfInt
		expected bool
	}{
		{"negative infinity", InfInt{n: -1, isInfinity: true}, true},
		{"positive infinity", InfInt{n: 1, isInfinity: true}, false},
		{"negative finite", InfInt{n: -5}, false},
		{"positive finite", InfInt{n: 5}, false},
		{"zero", InfInt{n: 0}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.input.IsNegInf()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestIsPosInf(t *testing.T) {
	testcases := []struct {
		name     string
		input    InfInt
		expected bool
	}{
		{"positive infinity", InfInt{n: 1, isInfinity: true}, true},
		{"negative infinity", InfInt{n: -1, isInfinity: true}, false},
		{"positive finite", InfInt{n: 5}, false},
		{"negative finite", InfInt{n: -5}, false},
		{"zero", InfInt{n: 0}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.input.IsPosInf()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestLess(t *testing.T) {
	testcases := []struct {
		name     string
		a        InfInt
		b        InfInt
		expected bool
	}{
		{"finite less than finite", InfInt{n: 3}, InfInt{n: 5}, true},
		{"finite greater than finite", InfInt{n: 5}, InfInt{n: 3}, false},
		{"equal finite", InfInt{n: 5}, InfInt{n: 5}, false},
		{"negative finite less than zero", InfInt{n: -1}, InfInt{n: 0}, true},
		{"finite less than positive inf", InfInt{n: 5}, InfInt{n: 1, isInfinity: true}, true},
		{"positive inf not less than finite", InfInt{n: 1, isInfinity: true}, InfInt{n: 5}, false},
		{"negative inf less than finite", InfInt{n: -1, isInfinity: true}, InfInt{n: 5}, true},
		{"finite not less than negative inf", InfInt{n: 5}, InfInt{n: -1, isInfinity: true}, false},
		{"negative inf less than positive inf", InfInt{n: -1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, true},
		{"positive inf not less than negative inf", InfInt{n: 1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, false},
		{"positive inf not less than positive inf", InfInt{n: 1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, false},
		{"negative inf not less than negative inf", InfInt{n: -1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.a.Less(tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestLte(t *testing.T) {
	testcases := []struct {
		name     string
		a        InfInt
		b        InfInt
		expected bool
	}{
		{"finite less than finite", InfInt{n: 3}, InfInt{n: 5}, true},
		{"finite greater than finite", InfInt{n: 5}, InfInt{n: 3}, false},
		{"equal finite", InfInt{n: 5}, InfInt{n: 5}, true},
		{"zero and zero", InfInt{n: 0}, InfInt{n: 0}, true},
		{"finite less than positive inf", InfInt{n: 5}, InfInt{n: 1, isInfinity: true}, true},
		{"positive inf not less than finite", InfInt{n: 1, isInfinity: true}, InfInt{n: 5}, false},
		{"negative inf less than finite", InfInt{n: -1, isInfinity: true}, InfInt{n: 5}, true},
		{"finite not less than negative inf", InfInt{n: 5}, InfInt{n: -1, isInfinity: true}, false},
		{"negative inf less than positive inf", InfInt{n: -1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, true},
		{"positive inf not less than negative inf", InfInt{n: 1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, false},
		{"positive inf equal to positive inf", InfInt{n: 1, isInfinity: true}, InfInt{n: 1, isInfinity: true}, true},
		{"negative inf equal to negative inf", InfInt{n: -1, isInfinity: true}, InfInt{n: -1, isInfinity: true}, true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.a.Lte(tc.b)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestMultiply(t *testing.T) {
	testcases := []struct {
		name     string
		infInt   InfInt
		other    InfInt
		expected InfInt
	}{
		{"both positive nums", NewInt(2), NewInt(3), NewInt(6)},
		{"positive and negative num", NewInt(2), NewInt(-3), NewInt(-6)},
		{"both negative nums", NewInt(-2), NewInt(-3), NewInt(6)},
		{"zero and num", NewInt(0), NewInt(5), NewInt(0)},
		{"num and zero", NewInt(5), NewInt(0), NewInt(0)},
		{"posinf * positive num", NewInf(1), NewInt(2), NewInf(1)},
		{"positive num * posinf", NewInt(2), NewInf(1), NewInf(1)},
		{"posinf * negative num", NewInf(1), NewInt(-2), NewInf(-1)},
		{"negative num * posinf", NewInt(-2), NewInf(1), NewInf(-1)},
		{"neginf * positive num", NewInf(-1), NewInt(2), NewInf(-1)},
		{"positive num * neginf", NewInt(2), NewInf(-1), NewInf(-1)},
		{"neginf * negative num", NewInf(-1), NewInt(-2), NewInf(1)},
		{"negative num * neginf", NewInt(-2), NewInf(-1), NewInf(1)},
		{"both positive infs", NewInf(1), NewInf(1), NewInf(1)},
		{"both negative infs", NewInf(-1), NewInf(-1), NewInf(1)},
		{"posinf * neginf", NewInf(1), NewInf(-1), NewInf(-1)},
		{"neginf * posinf", NewInf(-1), NewInf(1), NewInf(-1)},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.infInt.Multiply(tc.other)
			assert.Equal(t, tc.expected, actual)
		})
	}
	// test for panic: 0 * inf is undefined
	assert.Panics(t, func() { NewInf(1).Multiply(NewInt(0)) })
	assert.Panics(t, func() { NewInf(-1).Multiply(NewInt(0)) })
	assert.Panics(t, func() { NewInt(0).Multiply(NewInf(1)) })
	assert.Panics(t, func() { NewInt(0).Multiply(NewInf(-1)) })
}

func TestString(t *testing.T) {
	testcases := []struct {
		name     string
		input    InfInt
		expected string
	}{
		{"positive finite", InfInt{n: 5}, "5"},
		{"negative finite", InfInt{n: -5}, "-5"},
		{"zero", InfInt{n: 0}, "0"},
		{"positive infinity", InfInt{n: 1, isInfinity: true}, "+inf"},
		{"negative infinity", InfInt{n: -1, isInfinity: true}, "-inf"},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.input.String()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestSub(t *testing.T) {
	testcases := []struct {
		name     string
		infInt   InfInt
		other    InfInt
		expected InfInt
	}{
		{"posinf - neginf", NewInf(1), NewInf(-1), NewInf(1)},
		{"neginf - posing", NewInf(-1), NewInf(1), NewInf(-1)},
		{"posinf - num", NewInf(1), NewInt(2), NewInf(1)},
		{"num - posInf", NewInt(2), NewInf(1), NewInf(-1)},
		{"neginf - num", NewInf(-1), NewInt(2), NewInf(-1)},
		{"num - negInf", NewInt(2), NewInf(-1), NewInf(1)},
		{"both num", NewInt(2), NewInt(3), NewInt(-1)},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.infInt.Sub(tc.other)
			assert.Equal(t, tc.expected, actual)
		})
	}
	// test for panic
	panicCases := []struct {
		name   string
		infInt InfInt
	}{
		{"both positive", NewInf(1)},
		{"both negative", NewInf(-1)},
	}
	for _, pc := range panicCases {
		t.Run(pc.name, func(t *testing.T) {
			assert.Panics(t, func() { pc.infInt.Sub(pc.infInt) })
		})
	}
}

func TestToInt(t *testing.T) {
	testcases := []struct {
		name     string
		input    InfInt
		expected int
	}{
		{"positive num", NewInt(5), 5},
		{"negative num", NewInt(-5), -5},
		{"zero", NewInt(0), 0},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.input.ToInt()
			assert.Equal(t, tc.expected, actual)
		})
	}
	// test for panic
	assert.Panics(t, func() { NewInf(1).ToInt() })
	assert.Panics(t, func() { NewInf(-1).ToInt() })
}

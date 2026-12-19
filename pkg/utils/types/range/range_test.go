package rangetype

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/taskat/aoc/pkg/utils/types/infint"
)

func TestNew(t *testing.T) {
	type testCase struct {
		testName string
		start    int
		end      int
		expected Range
	}

	testCases := []testCase{
		{"Normal range", 1, 5, Range{start: infint.NewInt(1), end: infint.NewInt(5)}},
		{"Zero range", 0, 1, Range{start: infint.NewInt(0), end: infint.NewInt(1)}},
		{"Negative range", -5, -1, Range{start: infint.NewInt(-5), end: infint.NewInt(-1)}},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := New(tc.start, tc.end)
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test panic case
	t.Run("Test for panic", func(t *testing.T) {
		assert.Panics(t, func() {
			New(5, 1)
		})
	})
}

func TestNewAllInclusive(t *testing.T) {
	type testCase struct {
		testName string
		start    int
		end      int
		expected Range
	}

	testCases := []testCase{
		{"Normal range", 1, 5, Range{start: infint.NewInt(1), end: infint.NewInt(6)}},
		{"Zero range", 0, 0, Range{start: infint.NewInt(0), end: infint.NewInt(1)}},
		{"Negative range", -5, -1, Range{start: infint.NewInt(-5), end: infint.NewInt(0)}},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := NewAllInclusive(tc.start, tc.end)
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test panic case
	t.Run("Test for panic", func(t *testing.T) {
		assert.Panics(t, func() {
			NewAllInclusive(5, 1)
		})
	})
}

func TestNewAllExclusive(t *testing.T) {
	type testCase struct {
		testName string
		start    int
		end      int
		expected Range
	}

	testCases := []testCase{
		{"Normal range", 1, 5, Range{start: infint.NewInt(2), end: infint.NewInt(5)}},
		{"Zero range", -1, 1, Range{start: infint.NewInt(0), end: infint.NewInt(1)}},
		{"Negative range", -5, -1, Range{start: infint.NewInt(-4), end: infint.NewInt(-1)}},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := NewAllExclusive(tc.start, tc.end)
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test panic case
	t.Run("Test for panic", func(t *testing.T) {
		assert.Panics(t, func() {
			NewAllExclusive(5, 1)
		})
	})
}

func TestNewFromNegInf(t *testing.T) {
	testcases := []struct {
		name     string
		end      int
		expected Range
	}{
		{"positive end", 5, Range{start: infint.NewInf(-1), end: infint.NewInt(5)}},
		{"negative end", -5, Range{start: infint.NewInf(-1), end: infint.NewInt(-5)}},
		{"zero end", 0, Range{start: infint.NewInf(-1), end: infint.NewInt(0)}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := NewFromNegInf(tc.end)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNewFromInfInts(t *testing.T) {
	type testCase struct {
		testName string
		start    infint.InfInt
		end      infint.InfInt
		expected Range
	}

	testCases := []testCase{
		{"Normal range", infint.NewInt(1), infint.NewInt(5), Range{start: infint.NewInt(1), end: infint.NewInt(5)}},
		{"Zero range", infint.NewInt(0), infint.NewInt(1), Range{start: infint.NewInt(0), end: infint.NewInt(1)}},
		{"Negative range", infint.NewInt(-5), infint.NewInt(-1), Range{start: infint.NewInt(-5), end: infint.NewInt(-1)}},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := NewFromInfInts(tc.start, tc.end)
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test panic case
	t.Run("Test for panic", func(t *testing.T) {
		assert.Panics(t, func() {
			New(5, 1)
		})
	})
}

func TestNewToPosInf(t *testing.T) {
	testcases := []struct {
		name     string
		start    int
		expected Range
	}{
		{"positive start", 5, Range{start: infint.NewInt(5), end: infint.NewInf(1)}},
		{"negative start", -5, Range{start: infint.NewInt(-5), end: infint.NewInf(1)}},
		{"zero start", 0, Range{start: infint.NewInt(0), end: infint.NewInf(1)}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := NewToPosInf(tc.start)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func TestNewInfinity(t *testing.T) {
	expected := Range{start: infint.NewInf(-1), end: infint.NewInf(1)}
	actual := NewInfinity()
	assert.Equal(t, expected, actual)
}

func TestContains(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		value         int
		expectedValue bool
	}{
		{"Value inside range", New(1, 5), 3, true},
		{"Value at start", New(1, 5), 1, true},
		{"Value at end", New(1, 5), 5, false},
		{"Value below range", New(1, 5), 0, false},
		{"Value above range", New(1, 5), 6, false},
		{"From neginf", NewFromNegInf(5), -1000, true},
		{"To posinf", NewToPosInf(5), 1000, true},
		{"Infinity", NewInfinity(), 0, true},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.Contains(tc.value)
			assert.Equal(t, tc.expectedValue, result)
		})
	}
}

func TestEnd(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		expectedValue infint.InfInt
	}{
		{"Normal range", New(1, 5), infint.NewInt(5)},
		{"Negative range", New(-5, -1), infint.NewInt(-1)},
		{"Range ending at zero", New(-5, 0), infint.NewInt(0)},
		{"From neginf", NewFromNegInf(5), infint.NewInt(5)},
		{"To posinf", NewToPosInf(5), infint.NewInf(1)},
		{"Infinity", NewInfinity(), infint.NewInf(1)},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.End()
			assert.Equal(t, tc.expectedValue, result)
		})
	}
}

func TestLength(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		expectedValue int
	}{
		{"Normal range", New(1, 5), 4},
		{"Negative range", New(-5, -1), 4},
		{"Single element range", New(3, 4), 1},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.Length()
			assert.Equal(t, tc.expectedValue, result)
		})
	}
	// infinite ranges
	panicCases := []struct {
		name string
		r    Range
	}{
		{"from neg inf", NewFromNegInf(5)},
		{"to pos inf", NewToPosInf(5)},
		{"infinity", NewInfinity()},
	}
	for _, pc := range panicCases {
		t.Run(pc.name, func(t *testing.T) {
			assert.Panics(t, func() { pc.r.Length() })
		})
	}
}

func TestMerge(t *testing.T) {
	testCases := []struct {
		testName      string
		r1            Range
		r2            Range
		expectedValue bool
		expectedRange Range
	}{
		{"Overlapping ranges", New(1, 5), New(4, 8), true, New(1, 8)},
		{"Non-overlapping ranges", New(1, 3), New(4, 6), false, New(1, 3)},
		{"Touching ranges", New(1, 5), New(5, 10), true, New(1, 10)},
		{"Touching ranges reversed", New(5, 10), New(1, 5), true, New(1, 10)},
		{"One range inside another", New(1, 10), New(3, 7), true, New(1, 10)},
		{"Identical ranges", New(2, 6), New(2, 6), true, New(2, 6)},
		{"NegInf overlapping finite", NewFromNegInf(5), New(3, 8), true, NewFromNegInf(8)},
		{"PosInf overlapping finite", NewToPosInf(5), New(3, 8), true, NewToPosInf(3)},
		{"NegInf and PosInf overlapping", NewFromNegInf(5), NewToPosInf(3), true, NewInfinity()},
		{"NegInf and PosInf touching", NewFromNegInf(5), NewToPosInf(5), true, NewInfinity()},
		{"NegInf not overlapping finite", NewFromNegInf(3), New(4, 6), false, NewFromNegInf(3)},
		{"PosInf not overlapping finite", NewToPosInf(10), New(4, 6), false, NewToPosInf(10)},
		{"Infinity containing finite", NewInfinity(), New(1, 5), true, NewInfinity()},
		{"Finite inside infinity reversed", New(1, 5), NewInfinity(), true, NewInfinity()},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r1
			merged := result.Merge(tc.r2)
			assert.Equal(t, tc.expectedValue, merged)
			assert.Equal(t, tc.expectedRange, result)
		})
	}
}

func TestNegate(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		expectedRange Range
	}{
		{"Normal range", New(1, 5), New(-4, 0)},
		{"Negative range", New(-5, -1), New(2, 6)},
		{"Range spanning zero", New(-2, 2), New(-1, 3)},
		{"Range starting at zero", New(0, 5), New(-4, 1)},
		{"Single element range", New(3, 4), New(-3, -2)},
		{"From neginf", NewFromNegInf(5), NewToPosInf(-4)},
		{"To posinf", NewToPosInf(5), NewFromNegInf(-4)},
		{"Infinity", NewInfinity(), NewInfinity()},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.Negate()
			assert.Equal(t, tc.expectedRange, result)

			// negating twice must return the original range
			assert.Equal(t, tc.r, result.Negate())
		})
	}
}

func TestOverlaps(t *testing.T) {
	testCases := []struct {
		testName      string
		r1            Range
		r2            Range
		expectedValue bool
	}{
		{"Overlapping ranges", New(1, 5), New(4, 8), true},
		{"Non-overlapping ranges", New(1, 3), New(4, 6), false},
		{"Touching ranges", New(1, 5), New(5, 10), false},
		{"One range inside another", New(1, 10), New(3, 7), true},
		{"Identical ranges", New(2, 6), New(2, 6), true},
		{"NegInf overlapping finite", NewFromNegInf(5), New(3, 8), true},
		{"PosInf overlapping finite", NewToPosInf(5), New(3, 8), true},
		{"NegInf and PosInf overlapping", NewFromNegInf(5), NewToPosInf(3), true},
		{"NegInf and PosInf touching", NewFromNegInf(5), NewToPosInf(5), false},
		{"NegInf not overlapping finite", NewFromNegInf(3), New(4, 6), false},
		{"PosInf not overlapping finite", NewToPosInf(10), New(4, 6), false},
		{"Infinity containing finite", NewInfinity(), New(1, 5), true},
		{"Finite inside infinity reversed", New(1, 5), NewInfinity(), true},
		{"Infinity and infinity", NewInfinity(), NewInfinity(), true},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r1.Overlaps(tc.r2)
			assert.Equal(t, tc.expectedValue, result)
		})
	}
}

func TestSampleValue(t *testing.T) {
	testcases := []struct {
		name          string
		r             Range
		expectedValue int
	}{
		{"finite range", New(3, 5), 3},
		{"from neginf", NewFromNegInf(5), 4},
		{"to posinf", NewToPosInf(4), 4},
		{"infinity", NewInfinity(), 0},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.r.SampleValue()
			assert.Equal(t, tc.expectedValue, actual)
		})
	}
}

func TestScale(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		n             int
		expectedRange Range
	}{
		{"Scale by one", New(1, 5), 1, New(1, 5)},
		{"Scale by two", New(1, 5), 2, New(2, 10)},
		{"Scale by three", New(1, 5), 3, New(3, 15)},
		{"Negative range", New(-5, -1), 2, New(-10, -2)},
		{"Range spanning zero", New(-2, 2), 3, New(-6, 6)},
		{"Range starting at zero", New(0, 5), 2, New(0, 10)},
		{"Single element range", New(3, 4), 2, New(6, 8)},
		{"From neginf", NewFromNegInf(5), 2, NewFromNegInf(10)},
		{"To posinf", NewToPosInf(5), 2, NewToPosInf(10)},
		{"Infinity", NewInfinity(), 2, NewInfinity()},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.Scale(tc.n)
			assert.Equal(t, tc.expectedRange, result)
		})
	}
	// test for panic
	panicCases := []struct {
		name  string
		scale int
	}{
		{"negative number", -2},
		{"0", 0},
	}
	for _, pc := range panicCases {
		t.Run(pc.name, func(t *testing.T) {
			r := New(1, 5)
			assert.Panics(t, func() { r.Scale(pc.scale) })
		})
	}
}

func TestShift(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		n             int
		expectedRange Range
	}{
		{"Positive shift", New(1, 5), 3, New(4, 8)},
		{"Negative shift", New(1, 5), -3, New(-2, 2)},
		{"Zero shift", New(1, 5), 0, New(1, 5)},
		{"Shift across zero", New(-2, 2), 5, New(3, 7)},
		{"From neginf", NewFromNegInf(5), 3, NewFromNegInf(8)},
		{"To posinf", NewToPosInf(5), 3, NewToPosInf(8)},
		{"Infinity", NewInfinity(), 3, NewInfinity()},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.Shift(tc.n)
			assert.Equal(t, tc.expectedRange, result)
		})
	}
}

func TestStart(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		expectedValue infint.InfInt
	}{
		{"Normal range", New(1, 5), infint.NewInt(1)},
		{"Negative range", New(-5, -1), infint.NewInt(-5)},
		{"Range starting at zero", New(0, 5), infint.NewInt(0)},
		{"From neginf", NewFromNegInf(5), infint.NewInf(-1)},
		{"To posinf", NewToPosInf(5), infint.NewInt(5)},
		{"Infinity", NewInfinity(), infint.NewInf(-1)},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.Start()
			assert.Equal(t, tc.expectedValue, result)
		})
	}
}

func TestString(t *testing.T) {
	testCases := []struct {
		testName      string
		r             Range
		expectedValue string
	}{
		{"Normal range", New(1, 5), "[1, 5)"},
		{"Negative range", New(-5, -1), "[-5, -1)"},
		{"Single element range", New(3, 4), "[3, 4)"},
		{"From neginf", NewFromNegInf(5), "[-inf, 5)"},
		{"To posinf", NewToPosInf(5), "[5, +inf)"},
		{"Infinity", NewInfinity(), "[-inf, +inf)"},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.r.String()
			assert.Equal(t, tc.expectedValue, result)
		})
	}
}

package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppend(t *testing.T) {
	testcases := []struct {
		name          string
		times         Times
		elements      []int
		expectedTimes Times
	}{
		{"empty, no append", Times{}, nil, Times{t: []int{}}},
		{"empty, add value", Times{}, []int{1}, Times{t: []int{1}}},
		{"empty, add values", Times{}, []int{1, 2}, Times{t: []int{1, 2}}},
		{"contains values, no append", Times{t: []int{1}}, nil, Times{t: []int{1}}},
		{"contains values, add value", Times{t: []int{1}}, []int{1}, Times{t: []int{1, 1}}},
		{"contains values, add values", Times{t: []int{1}}, []int{1, 2}, Times{t: []int{1, 1, 2}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.times.Append(tc.elements...)
			assert.Equal(t, tc.expectedTimes, tc.times)
		})
	}
}

func TestAverage(t *testing.T) {
	testcases := []struct {
		name            string
		times           Times
		expectedAverage int
	}{
		{"no times", Times{}, 0},
		{"single time", Times{t: []int{1}}, 1},
		{"multiple times", Times{t: []int{1, 2, 3}}, 2},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualAverage := tc.times.Average()
			assert.Equal(t, tc.expectedAverage, actualAverage)
		})
	}
}

func TestMarshalJSON(t *testing.T) {
	times := Times{t: []int{2}}
	expectedJsonBytes := []byte("2")
	actualBytes, actualErr := times.MarshalJSON()
	assert.Equal(t, expectedJsonBytes, actualBytes)
	assert.Nil(t, actualErr)
}

func TestString(t *testing.T) {
	testcases := []struct {
		name           string
		times          Times
		expectedString string
	}{
		{"no times", Times{}, "-"},
		{"rounding of microsecond", Times{t: []int{1}}, "0 μs"},
		{"microsecond", Times{t: []int{10_000}}, "10 μs"},
		{"milisecond limit", Times{t: []int{10_000_000}}, "10 ms"},
		{"milisecond", Times{t: []int{230_000_000}}, "230 ms"},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualString := tc.times.String()
			assert.Equal(t, tc.expectedString, actualString)
		})
	}
}

func TestUnmarshalJSON(t *testing.T) {
	testcases := []struct {
		name          string
		input         []byte
		expectedTimes Times
		assertError   func(assert.TestingT, any, ...any) bool
	}{
		{"No error", []byte("35"), Times{t: []int{35}}, assert.Nil},
		{"Invalid bytes", []byte("apple"), Times{t: nil}, assert.NotNil},
	}
	for _, tc := range testcases {
		var times Times
		actualErr := times.UnmarshalJSON(tc.input)
		assert.Equal(t, tc.expectedTimes, times)
		tc.assertError(t, actualErr)
	}
}

package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAverage(t *testing.T) {
	testcases := []struct {
		name            string
		times           Times
		expectedAverage int
	}{
		{"no times", Times{}, 0},
		{"single time", Times{1}, 1},
		{"multiple times", Times{1, 2, 3}, 2},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualAverage := tc.times.Average()
			assert.Equal(t, tc.expectedAverage, actualAverage)
		})
	}
}

func TestMarshalJSON(t *testing.T) {
	times := Times{2}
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
		{"rounding of microsecond", Times{1}, "0 μs"},
		{"microsecond", Times{10_000}, "10 μs"},
		{"milisecond limit", Times{10_000_000}, "10 ms"},
		{"milisecond", Times{230_000_000}, "230 ms"},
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
		{"No error", []byte("35"), Times{35}, assert.Nil},
		{"Invalid bytes", []byte("apple"), Times(nil), assert.NotNil},
	}
	for _, tc := range testcases {
		var times Times
		actualErr := times.UnmarshalJSON(tc.input)
		assert.Equal(t, tc.expectedTimes, times)
		tc.assertError(t, actualErr)
	}
}

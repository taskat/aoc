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
		{"empty, no append", &times{}, nil, &times{t: []int{}}},
		{"empty, add value", &times{}, []int{1}, &times{t: []int{1}}},
		{"empty, add values", &times{}, []int{1, 2}, &times{t: []int{1, 2}}},
		{"contains values, no append", &times{t: []int{1}}, nil, &times{t: []int{1}}},
		{"contains values, add value", &times{t: []int{1}}, []int{1}, &times{t: []int{1, 1}}},
		{"contains values, add values", &times{t: []int{1}}, []int{1, 2}, &times{t: []int{1, 1, 2}}},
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
		{"no times", &times{}, 0},
		{"single time", &times{t: []int{1}}, 1},
		{"multiple times", &times{t: []int{1, 2, 3}}, 2},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualAverage := tc.times.Average()
			assert.Equal(t, tc.expectedAverage, actualAverage)
		})
	}
}

func TestMarshalJSON(t *testing.T) {
	times := &times{t: []int{2}}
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
		{"no times", &times{}, "-"},
		{"rounding of microsecond", &times{t: []int{1}}, "0 μs"},
		{"microsecond", &times{t: []int{10_000}}, "10 μs"},
		{"milisecond limit", &times{t: []int{10_000_000}}, "10 ms"},
		{"milisecond", &times{t: []int{230_000_000}}, "230 ms"},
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
		expectedTimes times
		assertError   func(assert.TestingT, any, ...any) bool
	}{
		{"No error", []byte("35"), times{t: []int{35}}, assert.Nil},
		{"Invalid bytes", []byte("apple"), times{t: nil}, assert.NotNil},
	}
	for _, tc := range testcases {
		var timesObject times
		actualErr := timesObject.UnmarshalJSON(tc.input)
		assert.Equal(t, tc.expectedTimes, timesObject)
		tc.assertError(t, actualErr)
	}
}

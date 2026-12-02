package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type fullResultMock struct {
	fullResult
}

func TestFullResultGetStars(t *testing.T) {
	testcases := []struct {
		name          string
		fullResult    FullResult
		expectedTotal int
	}{
		{"empty result", &fullResult{}, 0},
		{"empty years", &fullResult{2015: &yearResultMock{stars: 0}, 2016: &yearResultMock{stars: 0}}, 0},
		{"one year", &fullResult{2015: &yearResultMock{stars: 1}}, 1},
		{"multiple years", &fullResult{2015: &yearResultMock{stars: 2}, 2016: &yearResultMock{stars: 3}}, 5},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.fullResult.GetStars()
			assert.Equal(t, tc.expectedTotal, actual)
		})
	}
}

func TestGetYear(t *testing.T) {
	testcases := []struct {
		name               string
		fullResult         fullResult
		year               int
		expectedYearResult YearResult
		expectedFullResult fullResult
	}{
		{"empty result", fullResult{}, 2026, yearResult{}, fullResult{2026: yearResult{}}},
		{"year exists", fullResult{2026: yearResult{1: &dayResultMock{}}}, 2026, yearResult{1: &dayResultMock{}}, fullResult{2026: yearResult{1: &dayResultMock{}}}},
		{"year creating", fullResult{2025: yearResult{1: &dayResultMock{}}}, 2026, yearResult{}, fullResult{2025: yearResult{1: &dayResultMock{}}, 2026: yearResult{}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualDayResult := tc.fullResult.GetYear(tc.year)
			assert.Equal(t, tc.expectedYearResult, actualDayResult)
			assert.Equal(t, tc.expectedFullResult, tc.fullResult)
		})
	}
}

func TestFullResultMarshalJSON(t *testing.T) {
	fr := fullResult{1: yearResult{}}
	actualBytes, err := fr.MarshalJSON()
	expectedBytes := []byte(`{"_comment":"This file is generated. Do not edit manually.","Result":{"1":{}}}`)
	assert.Equal(t, expectedBytes, actualBytes)
	assert.Nil(t, err)
}

func TestFullResultMerge(t *testing.T) {
	testcases := []struct {
		name               string
		fullResult         fullResult
		other              fullResult
		expectedFullResult fullResult
	}{
		{"no new values", fullResult{2026: &yearResultMock{}}, fullResult{}, fullResult{2026: &yearResultMock{}}},
		{"merge, no override", fullResult{2025: &yearResultMock{stars: 1}, 2026: &yearResultMock{}}, fullResult{2026: &yearResultMock{}}, fullResult{2025: &yearResultMock{stars: 1}, 2026: &yearResultMock{}}},
		{"override", fullResult{2026: &yearResultMock{stars: 1}}, fullResult{2026: &yearResultMock{stars: 2}}, fullResult{2026: &yearResultMock{stars: 2}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.fullResult.Merge(&tc.other)
			assert.Equal(t, tc.expectedFullResult, tc.fullResult)
		})
	}
	// test for panic
	fr := fullResult{}
	other := &fullResultMock{}
	assert.Panics(t, func() { fr.Merge(other) })
}

func TestFullResultUnmarshalJSON(t *testing.T) {
	testcases := []struct {
		name               string
		input              []byte
		expectedFullResult fullResult
		assertError        func(assert.TestingT, any, ...any) bool
	}{
		{"No error", []byte(`{"Result":{"1":{}}}`), fullResult{1: yearResult{}}, assert.Nil},
		{"Invalid bytes", []byte("apple"), fullResult{}, assert.NotNil},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			fr := fullResult{}
			err := fr.UnmarshalJSON(tc.input)
			assert.Equal(t, tc.expectedFullResult, fr)
			tc.assertError(t, err)
		})
	}
}

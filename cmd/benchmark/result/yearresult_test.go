package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type dayResultMock struct {
	stars int
	dayResult
}

func (d dayResultMock) GetStars() int {
	return d.stars
}

func (d dayResultMock) Merge(DayResult) {}

func TestGetDay(t *testing.T) {
	testcases := []struct {
		name               string
		yearResult         YearResult
		day                int
		expectedDayResult  DayResult
		expectedYearResult YearResult
	}{
		{"empty result", YearResult{}, 1, dayResult{}, YearResult{1: dayResult{}}},
		{"day exists", YearResult{1: dayResult{1: &timesMock{}}}, 1, dayResult{1: &timesMock{}}, YearResult{1: dayResult{1: &timesMock{}}}},
		{"day creating", YearResult{1: dayResult{1: &timesMock{}}}, 2, dayResult{}, YearResult{1: dayResult{1: &timesMock{}}, 2: dayResult{}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualDayResult := tc.yearResult.GetDay(tc.day)
			assert.Equal(t, tc.expectedDayResult, actualDayResult)
			assert.Equal(t, tc.expectedYearResult, tc.yearResult)
		})
	}
}

func TestYearResultGetStars(t *testing.T) {
	testcases := []struct {
		name          string
		yearResult    YearResult
		expectedStars int
	}{
		{"empty year", YearResult{}, 0},
		{"single day", YearResult{1: dayResultMock{stars: 2}}, 2},
		{"multiple days", YearResult{1: dayResultMock{stars: 2}, 2: dayResultMock{stars: 1}}, 3},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualStars := tc.yearResult.GetStars()
			assert.Equal(t, tc.expectedStars, actualStars)
		})
	}
}

func TestYearResultMerge(t *testing.T) {
	testcases := []struct {
		name               string
		yearResult         YearResult
		other              YearResult
		expectedYearResult YearResult
	}{
		{"no new values", YearResult{1: dayResultMock{}}, YearResult{}, YearResult{1: dayResultMock{}}},
		{"merge, no override", YearResult{1: dayResultMock{}, 2: dayResultMock{}}, YearResult{2: dayResultMock{}}, YearResult{1: dayResultMock{}, 2: dayResultMock{}}},
		{"override", YearResult{1: dayResultMock{stars: 1}}, YearResult{1: dayResultMock{stars: 2}}, YearResult{1: dayResultMock{stars: 1}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.yearResult.Merge(tc.other)
			assert.Equal(t, tc.expectedYearResult, tc.yearResult)
		})
	}
}

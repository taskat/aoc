package main

import (
	"taskat/aoc/cmd/benchmark/result"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/stretchr/testify/assert"
)

func patchDate(year int, month time.Month, day int) {
	gomonkey.ApplyFunc(time.Now, func() time.Time {
		return time.Date(year, month, day,
			14, 06, 0, 0, time.UTC)
	})
}

type yearResultMock struct {
	stars int
	result.YearResult
}

func (y yearResultMock) GetStars() int {
	return y.stars
}

type dayResultMock struct {
	stars int
	part  result.Times
	found bool
	result.DayResult
}

func (d dayResultMock) GetPart(int) (result.Times, bool) {
	return d.part, d.found
}

func (d dayResultMock) GetStars() int {
	return d.stars
}

type timesMock struct {
	result.Times
}

func (timesMock) String() string {
	return "timesmock"
}

func TestCollectedStars(t *testing.T) {
	testcases := []struct {
		name          string
		input         FullResult
		expectedTotal int
	}{
		{"empty result", FullResult{}, 0},
		{"empty years", FullResult{2015: yearResultMock{stars: 0}, 2016: yearResultMock{stars: 0}}, 0},
		{"one year", FullResult{2015: yearResultMock{stars: 1}}, 1},
		{"multiple years", FullResult{2015: yearResultMock{stars: 2}, 2016: yearResultMock{stars: 3}}, 5},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := collectedStars(tc.input)
			assert.Equal(t, tc.expectedTotal, actual)
		})
	}
}

func TestCustomFuncMap(t *testing.T) {
	funcs := customFuncMap()
	assert.Equal(t, 7, len(funcs))
	expectedFunctionNames := []string{"collectedStars", "dailyStars", "partTime",
		"totalStars", "starString", "yearlyMaxStars", "yearlyStars"}
	for _, expectedFunctionName := range expectedFunctionNames {
		assert.Contains(t, funcs, expectedFunctionName)
	}
}

func TestDailyStars(t *testing.T) {
	testcases := []struct {
		name          string
		dayResult     dayResult
		expectedStars string
	}{
		{"empty result", dayResultMock{}, ""},
		{"no star", dayResultMock{stars: 0}, ""},
		{"one star", dayResultMock{stars: 1}, "⭐"},
		{"two stars", dayResultMock{stars: 2}, "⭐⭐"},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualStars := dailyStars(tc.dayResult)
			assert.Equal(t, tc.expectedStars, actualStars)
		})
	}
}

func TestPartTime(t *testing.T) {
	testcases := []struct {
		name         string
		dayResult    result.DayResult
		part         int
		expectedTime string
	}{
		{"empty result", dayResultMock{}, 1, "-"},
		{"part not found", dayResultMock{part: nil, found: false}, 2, "-"},
		{"part found", dayResultMock{part: timesMock{}, found: true}, 1, "timesmock"},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualTime := partTime(tc.dayResult, tc.part)
			assert.Equal(t, tc.expectedTime, actualTime)
		})
	}
}

func TestStarString(t *testing.T) {
	assert.Equal(t, "⭐", starString())
}

func TestTotalStars(t *testing.T) {
	testcases := []struct {
		name               string
		year               int
		expectedTotalStars int
	}{
		{"2014", 2014, 0},
		{"2015", 2015, 50},
		{"2016", 2016, 100},
		{"2020", 2020, 300},
		{"2025", 2025, 524},
		{"2026", 2026, 548},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			patchDate(tc.year, time.December, 30)
			actualTotalStars := totalStars()
			assert.Equal(t, tc.expectedTotalStars, actualTotalStars)
		})
	}
	// test for panic
	patchDate(10_000, time.December, 31)
	assert.Panics(t, func() { totalStars() })
}

func TestYearlyMaxTheoreticalStars(t *testing.T) {
	testcases := []struct {
		name          string
		year          int
		expectedStars int
	}{
		{"2014", 2014, 0},
		{"2015", 2015, 50},
		{"2016", 2016, 50},
		{"2020", 2020, 50},
		{"2025", 2025, 24},
		{"2026", 2026, 24},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualStars := yearlyMaxTheoreticalStars(tc.year)
			assert.Equal(t, tc.expectedStars, actualStars)
		})
	}
	// test for panic
	assert.Panics(t, func() { yearlyMaxTheoreticalStars(10_000) })
}

func TestYearlyMaxStars(t *testing.T) {
	testcases := []struct {
		name          string
		currentYear   int
		currentMonth  time.Month
		currentDay    int
		inputYear     int
		expectedStars int
	}{
		{"previous year", 2026, 0, 0, 2024, 50},
		{"future year", 2026, 0, 0, 2027, 0},
		{"this year, before december", 2026, time.November, 0, 2026, 0},
		{"this year, during the challanges", 2026, time.December, 6, 2026, 12},
		{"this year, after the challanges", 2026, time.December, 31, 2026, 24},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			patchDate(tc.currentYear, tc.currentMonth, tc.currentDay)
			actualStars := yearlyMaxStars(tc.inputYear)
			assert.Equal(t, tc.expectedStars, actualStars)
		})
	}
}

package main

import (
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

func TestCollectedStart(t *testing.T) {
	testcases := []struct {
		name          string
		input         FullResult
		expectedTotal int
	}{
		{"empty result", FullResult{}, 0},
		{"empty years", FullResult{2015: YearResult{}, 2016: YearResult{}}, 0},
		{"one year with one day", FullResult{2015: YearResult{1: DayResult{1: Times{1}}}}, 1},
		{"one year, with multiple days",
			FullResult{2015: YearResult{
				1: DayResult{1: Times{1}, 2: Times{2, 3}},
				2: DayResult{1: Times{4, 5, 6}}}},
			3,
		},
		{
			"multiple years",
			FullResult{
				2015: YearResult{
					1: DayResult{1: Times{1}, 2: Times{2, 3}},
					2: DayResult{1: Times{4, 5, 6}}},
				2016: YearResult{
					1: DayResult{1: Times{7}, 2: Times{8, 9}},
					2: DayResult{1: Times{10}}},
			},
			6,
		},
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
		dayResult     DayResult
		expectedStars string
	}{
		{"empty result", DayResult{}, ""},
		{"no star", DayResult{0: Times{1}}, ""},
		{"one star", DayResult{1: Times{1}}, "⭐"},
		{"two stars", DayResult{1: Times{1}, 2: Times{2}}, "⭐⭐"},
		{"two stars, but 3 results", DayResult{1: Times{1}, 2: Times{2}, 3: Times{3}}, "⭐⭐"},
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
		dayResult    DayResult
		part         int
		expectedTime string
	}{
		{"empty result", DayResult{}, 1, "-"},
		{"part not found", DayResult{1: Times{1}}, 2, "-"},
		{"part found", DayResult{1: Times{100_000}, 2: Times{2}}, 1, "100 μs"},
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

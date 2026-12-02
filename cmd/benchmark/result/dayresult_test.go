package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type timesMock struct {
	valuesAppended []int
}

func (t *timesMock) Append(values ...int) {
	t.valuesAppended = append(t.valuesAppended, values...)
}

func (timesMock) String() string { return "" }

func TestAddBenchmarkResult(t *testing.T) {
	dayResult := DayResult{
		1: &timesMock{},
		2: &timesMock{},
	}
	dayResult.AddBenchmarkResult(1, 2)
	expectedDayResult := DayResult{
		1: &timesMock{valuesAppended: []int{2}},
		2: &timesMock{},
	}
	assert.Equal(t, expectedDayResult, dayResult)
}

func TestGetStars(t *testing.T) {
	testcases := []struct {
		name          string
		dayResult     DayResult
		expectedStars int
	}{
		{"no stars", DayResult{}, 0},
		{"part one", DayResult{1: &timesMock{}}, 1},
		{"part two", DayResult{2: &timesMock{}}, 1},
		{"both parts", DayResult{1: &timesMock{}, 2: &timesMock{}}, 2},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualStars := tc.dayResult.GetStars()
			assert.Equal(t, tc.expectedStars, actualStars)
		})
	}
}

func TestMerge(t *testing.T) {
	testcases := []struct {
		name              string
		dayResult         DayResult
		other             DayResult
		expectedDayResult DayResult
	}{
		{"no new values", DayResult{1: &timesMock{}}, DayResult{}, DayResult{1: &timesMock{}}},
		{"merge, no override", DayResult{1: &timesMock{}}, DayResult{2: &timesMock{}}, DayResult{1: &timesMock{}, 2: &timesMock{}}},
		{"override", DayResult{1: &timesMock{valuesAppended: []int{1}}}, DayResult{1: &timesMock{valuesAppended: []int{2}}}, DayResult{1: &timesMock{valuesAppended: []int{2}}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.dayResult.Merge(tc.other)
			assert.Equal(t, tc.expectedDayResult, tc.dayResult)
		})
	}
}

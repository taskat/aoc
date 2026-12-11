package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type timesMock struct {
	valuesAppended []int
	times
}

func (t *timesMock) Append(values ...int) {
	t.valuesAppended = append(t.valuesAppended, values...)
}

func (timesMock) String() string { return "" }

func TestAddBenchmarkResult(t *testing.T) {
	testcases := []struct {
		name              string
		dayResult         dayResult
		part              int
		time              int
		expectedDayResult dayResult
	}{
		{"empty dayresult", make(dayResult, 0), 1, 2, dayResult{1: &times{[]int{2}}}},
		{"already has values",
			dayResult{
				1: &timesMock{},
				2: &timesMock{},
			},
			1,
			2,
			dayResult{
				1: &timesMock{valuesAppended: []int{2}},
				2: &timesMock{},
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.dayResult.AddBenchmarkResult(tc.part, tc.time)
			assert.Equal(t, tc.expectedDayResult, tc.dayResult)
		})
	}
}

func TestGetPart(t *testing.T) {
	testcases := []struct {
		name          string
		part          int
		dayResult     dayResult
		expectedTimes Times
		expectedOk    bool
	}{
		{"part exists", 1, dayResult{1: &timesMock{valuesAppended: []int{1}}}, &timesMock{valuesAppended: []int{1}}, true},
		{"part not exists", 2, dayResult{1: &timesMock{valuesAppended: []int{1}}}, nil, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualTimes, actualOk := tc.dayResult.GetPart(tc.part)
			assert.Equal(t, tc.expectedTimes, actualTimes)
			assert.Equal(t, tc.expectedOk, actualOk)
		})
	}
}

func TestDayResultGetStars(t *testing.T) {
	testcases := []struct {
		name          string
		dayResult     DayResult
		expectedStars int
	}{
		{"no stars", dayResult{}, 0},
		{"part one", dayResult{1: &timesMock{}}, 1},
		{"part two", dayResult{2: &timesMock{}}, 1},
		{"both parts", dayResult{1: &timesMock{}, 2: &timesMock{}}, 2},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualStars := tc.dayResult.GetStars()
			assert.Equal(t, tc.expectedStars, actualStars)
		})
	}
}

func TestDayResultMerge(t *testing.T) {
	testcases := []struct {
		name              string
		dayResult         DayResult
		other             DayResult
		expectedDayResult DayResult
	}{
		{"no new values", dayResult{1: &timesMock{}}, dayResult{}, dayResult{1: &timesMock{}}},
		{"merge, no override", dayResult{1: &timesMock{}}, dayResult{2: &timesMock{}}, dayResult{1: &timesMock{}, 2: &timesMock{}}},
		{"override", dayResult{1: &timesMock{valuesAppended: []int{1}}}, dayResult{1: &timesMock{valuesAppended: []int{2}}}, dayResult{1: &timesMock{valuesAppended: []int{2}}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.dayResult.Merge(tc.other)
			assert.Equal(t, tc.expectedDayResult, tc.dayResult)
		})
	}
	// test for panic
	d1 := dayResult{}
	d2 := &dayResultMock{}
	assert.Panics(t, func() { d1.Merge(d2) })
}

func TestDayResultUnmarshalJSON(t *testing.T) {
	testcases := []struct {
		name              string
		data              string
		assertError       func(assert.TestingT, any, ...any) bool
		expectedDayResult dayResult
	}{
		{"unmarshal fails", "appletree", assert.NotNil, dayResult{}},
		{"empty dayResult", "{}", assert.Nil, dayResult{}},
		{"non-empty dayResult", `{"1": 2}`, assert.Nil, dayResult{1: &times{[]int{2}}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			d := dayResult{}
			actualErr := d.UnmarshalJSON([]byte(tc.data))
			tc.assertError(t, actualErr)
			assert.Equal(t, tc.expectedDayResult, d)
		})
	}
}

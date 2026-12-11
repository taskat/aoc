package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type yearResultMock struct {
	stars int
	yearResult
}

func (y yearResultMock) GetStars() int {
	return y.stars
}

func (y *yearResultMock) Merge(other YearResult) {
	otherMock, ok := other.(*yearResultMock)
	if !ok {
		panic("not yearResultMock")
	}
	y.stars = otherMock.stars
}

type dayResultMock struct {
	stars int
	dayResult
}

func (d dayResultMock) GetStars() int {
	return d.stars
}

func (d *dayResultMock) Merge(other DayResult) {
	otherMock, ok := other.(*dayResultMock)
	if !ok {
		panic("not dayResultMock")
	}
	d.stars = otherMock.stars
}

func TestGetDay(t *testing.T) {
	testcases := []struct {
		name               string
		yearResult         yearResult
		day                int
		expectedDayResult  DayResult
		expectedYearResult yearResult
	}{
		{"empty result", yearResult{}, 1, dayResult{}, yearResult{1: dayResult{}}},
		{"day exists", yearResult{1: dayResult{1: &timesMock{}}}, 1, dayResult{1: &timesMock{}}, yearResult{1: dayResult{1: &timesMock{}}}},
		{"day creating", yearResult{1: dayResult{1: &timesMock{}}}, 2, dayResult{}, yearResult{1: dayResult{1: &timesMock{}}, 2: dayResult{}}},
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
		yearResult    yearResult
		expectedStars int
	}{
		{"empty year", yearResult{}, 0},
		{"single day", yearResult{1: &dayResultMock{stars: 2}}, 2},
		{"multiple days", yearResult{1: &dayResultMock{stars: 2}, 2: &dayResultMock{stars: 1}}, 3},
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
		yearResult         yearResult
		other              yearResult
		expectedYearResult yearResult
	}{
		{"no new values", yearResult{1: &dayResultMock{}}, yearResult{}, yearResult{1: &dayResultMock{}}},
		{"merge, no override", yearResult{1: &dayResultMock{}, 2: &dayResultMock{}}, yearResult{2: &dayResultMock{}}, yearResult{1: &dayResultMock{}, 2: &dayResultMock{}}},
		{"override", yearResult{1: &dayResultMock{stars: 1}}, yearResult{1: &dayResultMock{stars: 2}}, yearResult{1: &dayResultMock{stars: 2}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.yearResult.Merge(tc.other)
			assert.Equal(t, tc.expectedYearResult, tc.yearResult)
		})
	}
	// test for panic
	yr1 := yearResult{1: dayResult{}}
	yr2 := yearResult{1: &dayResultMock{}}
	assert.Panics(t, func() { yr1.Merge(yr2) })

	yr3 := &yearResultMock{}
	assert.Panics(t, func() { yr1.Merge(yr3) })
}

func TestYearResultUnmarshalJSON(t *testing.T) {
	testcases := []struct {
		name               string
		data               string
		assertError        func(assert.TestingT, any, ...any) bool
		expectedYearResult yearResult
	}{
		{"unmarshal fails", "appletree", assert.NotNil, yearResult{}},
		{"empty dayResult", "{}", assert.Nil, yearResult{}},
		{"non-empty dayResult", `{"1": {}}`, assert.Nil, yearResult{1: dayResult{}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			y := yearResult{}
			actualErr := y.UnmarshalJSON([]byte(tc.data))
			tc.assertError(t, actualErr)
			assert.Equal(t, tc.expectedYearResult, y)
		})
	}
}

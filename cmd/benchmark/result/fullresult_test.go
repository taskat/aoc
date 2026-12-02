package result

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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

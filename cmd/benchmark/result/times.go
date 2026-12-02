package result

import (
	"encoding/json"
	"fmt"

	"github.com/taskat/aoc/pkg/utils/iterutils"
)

// Times represents a list of benchmark Times
// It is a slice of ints, where each int is a time in nanoseconds
type Times []int

// Average returns the Average time in nanoseconds
// If there are no times, it returns 0
func (t Times) Average() int {
	if len(t) == 0 {
		return 0
	}
	sum := iterutils.Sum(iterutils.NewFromSlice(t))
	return sum / len(t)
}

// MarshalJSON marshals the average time as a JSON number
func (t Times) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, "%d", t.Average()), nil
}

// String returns a string representation of the times
func (t Times) String() string {
	if len(t) == 0 {
		return "-"
	}
	avg := t.Average()
	if avg < 10_000_000 {
		return fmt.Sprintf("%d μs", avg/1_000)
	}
	return fmt.Sprintf("%d ms", avg/1_000_000)
}

// UnmarshalJSON unmarshals a JSON number into a times slice with a single element
func (t *Times) UnmarshalJSON(data []byte) error {
	var avg int
	err := json.Unmarshal(data, &avg)
	if err != nil {
		return err
	}
	*t = append(*t, avg)
	return nil
}

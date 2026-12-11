package result

import (
	"encoding/json"
	"fmt"

	"github.com/taskat/aoc/pkg/utils/iterutils"
)

type Times interface {
	Append(elements ...int)
	Average() int
	json.Marshaler
	fmt.Stringer
	json.Unmarshaler
}

// Times represents a list of benchmark Times
// It is a slice of ints, where each int is a time in nanoseconds
type times struct {
	t []int
}

// newTimes create a new times object
func newTimes() *times {
	return &times{t: make([]int, 0)}
}

// Append appends the new element(s) to the slice
func (t *times) Append(elements ...int) {
	if t.t == nil {
		t.t = make([]int, 0, len(elements))
	}
	t.t = append(t.t, elements...)
}

// Average returns the Average time in nanoseconds
// If there are no times, it returns 0
func (t *times) Average() int {
	if len(t.t) == 0 {
		return 0
	}
	sum := iterutils.Sum(iterutils.NewFromSlice(t.t))
	return sum / len(t.t)
}

// MarshalJSON marshals the average time as a JSON number
func (t *times) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, "%d", t.Average()), nil
}

// String returns a string representation of the times
func (t *times) String() string {
	if len(t.t) == 0 {
		return "-"
	}
	avg := t.Average()
	if avg < 10_000_000 {
		return fmt.Sprintf("%d μs", avg/1_000)
	}
	return fmt.Sprintf("%d ms", avg/1_000_000)
}

// UnmarshalJSON unmarshals a JSON number into a times slice with a single element
func (t *times) UnmarshalJSON(data []byte) error {
	var avg int
	err := json.Unmarshal(data, &avg)
	if err != nil {
		return err
	}
	t.t = append(t.t, avg)
	return nil
}

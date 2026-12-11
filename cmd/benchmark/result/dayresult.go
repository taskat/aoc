package result

import (
	"encoding/json"
	"maps"
)

type DayResult interface {
	AddBenchmarkResult(part, t int)
	GetPart(part int) (Times, bool)
	GetStars() int
	Merge(DayResult)
}

// DayResult represents the benchmark results for a day
// It is a map of part to times
type dayResult map[int]Times

// AddBenchmarkResult adds a benchmark result for the given part
// It appends the time to the list of times for that part
// If the part doesn't exist, it creates it
func (d dayResult) AddBenchmarkResult(part int, t int) {
	timesObj := d[part]
	if timesObj == nil {
		timesObj = newTimes()
	}
	timesObj.Append(t)
	d[part] = timesObj
}

// GetPart returns the part of the dayResult if exist, and a boolean to show if it exists
func (d dayResult) GetPart(part int) (Times, bool) {
	t, ok := d[part]
	return t, ok
}

// GetStars returns the number of stars collected for this day
func (d dayResult) GetStars() int {
	count := 0
	if _, ok := d[1]; ok {
		count++
	}
	if _, ok := d[2]; ok {
		count++
	}
	return count
}

// Merge overrides the times for each part with the times from the other dayResult
func (d dayResult) Merge(other DayResult) {
	otherDayResult, ok := other.(dayResult)
	if !ok {
		panic("not dayResult")
	}
	maps.Copy(d, otherDayResult)
}

// UnmarshalJSON is a custom unmarshaler for dayResult
func (d *dayResult) UnmarshalJSON(data []byte) error {
	m := make(map[int]times, 0)
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	res := make(dayResult, len(m))
	for part, t := range m {
		res[part] = &t
	}
	*d = res
	return nil
}

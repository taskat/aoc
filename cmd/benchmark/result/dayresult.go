package result

import "maps"

type times interface {
	Append(...int)
	String() string
}

// DayResult represents the benchmark results for a day
// It is a map of part to times
type DayResult map[int]times

// AddBenchmarkResult adds a benchmark result for the given part
// It appends the time to the list of times for that part
// If the part doesn't exist, it creates it
func (d DayResult) AddBenchmarkResult(part int, t int) {
	times := d[part]
	times.Append(t)
	d[part] = times
}

// GetStars returns the number of stars collected for this day
func (d DayResult) GetStars() int {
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
func (d DayResult) Merge(other DayResult) {
	maps.Copy(d, other)
}

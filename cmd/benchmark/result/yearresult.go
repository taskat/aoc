package result

// YearResult represents the benchmark results for a year
// It is a map of day to dayResult
type YearResult map[int]DayResult

// GetDay gets the dayResult for the given day, creating it if it doesn't exist
func (y YearResult) GetDay(day int) DayResult {
	if y[day] == nil {
		y[day] = make(dayResult)
	}
	return y[day]
}

// GetStars returns the number of stars collected in this year
func (y YearResult) GetStars() int {
	count := 0
	for _, dr := range y {
		count += dr.GetStars()
	}
	return count
}

// merge merges another yearResult into this one
func (y YearResult) Merge(other YearResult) {
	for day, dr := range other {
		y.GetDay(day).Merge(dr)
	}
}

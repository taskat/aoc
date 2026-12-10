package result

import "encoding/json"

type YearResult interface {
	GetDay(day int) DayResult
	GetStars() int
	Merge(other YearResult)
}

// YearResult represents the benchmark results for a year
// It is a map of day to dayResult
type yearResult map[int]DayResult

// GetDay gets the dayResult for the given day, creating it if it doesn't exist
func (y yearResult) GetDay(day int) DayResult {
	if y[day] == nil {
		y[day] = make(dayResult)
	}
	return y[day]
}

// GetStars returns the number of stars collected in this year
func (y yearResult) GetStars() int {
	count := 0
	for _, dr := range y {
		count += dr.GetStars()
	}
	return count
}

// merge merges another yearResult into this one
func (y yearResult) Merge(other YearResult) {
	otherYearResult, ok := other.(yearResult)
	if !ok {
		panic("not yearResult")
	}
	for day, dr := range otherYearResult {
		y.GetDay(day).Merge(dr)
	}
}

// UnmarshalJSON is a custom unmarshaler for yearResult
func (y *yearResult) UnmarshalJSON(data []byte) error {
	aux := struct {
		Result map[int]dayResult
	}{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	res := make(yearResult, len(aux.Result))
	for day, d := range aux.Result {
		res[day] = d
	}
	*y = res
	return nil
}

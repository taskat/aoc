package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"taskat/aoc/cmd/benchmark/result"

	"github.com/taskat/aoc/pkg/common"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// FullResult represents the full benchmark results
// It is a map of year to yearResult
type FullResult map[int]result.YearResult

// FromFile reads the benchmark results from the given file
func FromFile(file string) FullResult {
	bytes, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return make(FullResult)
		}
		common.QuitIfError(err, "Error reading "+file+":")
	}
	var existing FullResult
	err = json.Unmarshal(bytes, &existing)
	common.QuitIfError(err, "Error unmarshalling "+file+":")
	return existing
}

// getYear gets the yearResult for the given year, creating it if it doesn't exist
func (f FullResult) getYear(year int) result.YearResult {
	if f[year] == nil {
		var yr result.YearResult
		f[year] = yr
	}
	return f[year]
}

// MarshalJSON marshals the fullResult as a JSON object
// It also appends a comment at the top
func (f FullResult) MarshalJSON() ([]byte, error) {
	type Alias FullResult
	return json.Marshal(&struct {
		Comment string `json:"_comment"`
		Result  *Alias
	}{
		Comment: "This file is generated. Do not edit manually.",
		Result:  (*Alias)(&f),
	})
}

// merge merges another fullResult into this one
func (f FullResult) merge(other FullResult) {
	for year, yr := range other {
		f.getYear(year).Merge(yr)
	}
}

// UnmarshalJSON unmarshals a JSON object into a fullResult
// It ignores the comment at the top
func (f *FullResult) UnmarshalJSON(data []byte) error {
	type Alias FullResult
	aux := &struct {
		Result Alias
	}{}
	err := json.Unmarshal(data, &aux)
	if err != nil {
		return err
	}
	*f = FullResult(aux.Result)
	return nil
}

// updateResults updates the results from the content of the given file.
// The file is expected to be in the format produced by `go test -bench . -benchmem -run=^$ -count=3 ./... > benchmark.txt`
func (f FullResult) updateResults(file string) {
	parsedResults := parse(file)
	f.merge(parsedResults)
}

// saveToFile saves the fullResult to the given file
func (f FullResult) saveToFile(file string) {
	bytes, err := json.MarshalIndent(f, "", "  ")
	common.QuitIfError(err, "Error marshalling results:")
	err = os.WriteFile(file, bytes, 0644)
	common.QuitIfError(err, "Error writing "+file+":")
}

// parse parses the benchmark results from the given file
func parse(file string) FullResult {
	data, err := os.ReadFile(file)
	common.QuitIfError(err, "Error reading file:")
	lines := strings.Split(string(data), "\n")
	allResults := make(FullResult)
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "pkg: ") {
			var currentYear, currentDay int
			stringutils.Sscanf(line, "pkg: github.com/taskat/aoc/internal/years/%d/%d", &currentYear, &currentDay)
			yearResult := allResults.getYear(currentYear)
			dayResult := yearResult.GetDay(currentDay)
			offset := parsePackageResult(lines[i+1:], dayResult)
			i += offset
		}
	}
	return allResults
}

// parsePackageResult parses the benchmark results for a single package
// It returns the number of lines parsed
func parsePackageResult(lines []string, current result.DayResult) int {
	for i, line := range lines {
		if strings.HasPrefix(line, "PASS") {
			return i
		}
		if strings.HasPrefix(line, "pkg: ") {
			fmt.Println("Failed to parse package result, got new package line")
			os.Exit(1)
		}
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[3] != "ns/op" {
			continue
		}
		name, _, _ := strings.Cut(fields[0], "-")
		var _day, part int
		stringutils.Sscanf(name, "Benchmark_Day_%d_Part%d", &_day, &part)
		ns, err := strconv.ParseFloat(fields[2], 64)
		if err != nil {
			continue
		}
		current.AddBenchmarkResult(part, int(ns))
	}
	return len(lines)
}

package result

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/stretchr/testify/assert"
)

type fullResultMock struct {
	fullResult
}

func TestFromFile(t *testing.T) {
	testcases := []struct {
		name               string
		readFilePatchError error
		expectedFullResult FullResult
	}{
		{"file not exist", os.ErrNotExist, &fullResult{}},
		{"unmarshal succeeds", nil, &fullResult{1: yearResult{}}},
	}
	unmarshalPatch := func(b []byte, v any) error {
		fr, ok := v.(*FullResult)
		if !ok {
			panic("value is not fullResult")
		}
		*fr = &fullResult{1: yearResult{}}
		return nil
	}
	patches := gomonkey.ApplyFunc(json.Unmarshal, unmarshalPatch)
	defer func() { patches.Reset() }()
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			readFilePatch := func(s string) ([]byte, error) { return []byte(`{"Result":{"1":{}}}`), tc.readFilePatchError }
			patches.ApplyFunc(os.ReadFile, readFilePatch)
			actualFullResult := FromFile("")
			assert.Equal(t, tc.expectedFullResult, actualFullResult)
		})
	}
	// test for panic
	patches.ApplyFunc(os.ReadFile, func(string) ([]byte, error) { return nil, fmt.Errorf("") })
	assert.Panics(t, func() { FromFile("") })

	patches.ApplyFunc(os.ReadFile, func(string) ([]byte, error) { return nil, nil })
	patches.ApplyFunc(json.Unmarshal, func([]byte, any) error { return fmt.Errorf("") })
	assert.Panics(t, func() { FromFile("") })
}

func TestFullResultGetStars(t *testing.T) {
	testcases := []struct {
		name          string
		fullResult    FullResult
		expectedTotal int
	}{
		{"empty result", &fullResult{}, 0},
		{"empty years", &fullResult{2015: &yearResultMock{stars: 0}, 2016: &yearResultMock{stars: 0}}, 0},
		{"one year", &fullResult{2015: &yearResultMock{stars: 1}}, 1},
		{"multiple years", &fullResult{2015: &yearResultMock{stars: 2}, 2016: &yearResultMock{stars: 3}}, 5},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actual := tc.fullResult.GetStars()
			assert.Equal(t, tc.expectedTotal, actual)
		})
	}
}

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

func TestFullResultMarshalJSON(t *testing.T) {
	fr := fullResult{1: yearResult{}}
	actualBytes, err := fr.MarshalJSON()
	expectedBytes := []byte(`{"_comment":"This file is generated. Do not edit manually.","Result":{"1":{}}}`)
	assert.Equal(t, expectedBytes, actualBytes)
	assert.Nil(t, err)
}

func TestFullResultMerge(t *testing.T) {
	testcases := []struct {
		name               string
		fullResult         fullResult
		other              fullResult
		expectedFullResult fullResult
	}{
		{"no new values", fullResult{2026: &yearResultMock{}}, fullResult{}, fullResult{2026: &yearResultMock{}}},
		{"merge, no override", fullResult{2025: &yearResultMock{stars: 1}, 2026: &yearResultMock{}}, fullResult{2026: &yearResultMock{}}, fullResult{2025: &yearResultMock{stars: 1}, 2026: &yearResultMock{}}},
		{"override", fullResult{2026: &yearResultMock{stars: 1}}, fullResult{2026: &yearResultMock{stars: 2}}, fullResult{2026: &yearResultMock{stars: 2}}},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.fullResult.Merge(&tc.other)
			assert.Equal(t, tc.expectedFullResult, tc.fullResult)
		})
	}
	// test for panic
	fr := fullResult{}
	other := &fullResultMock{}
	assert.Panics(t, func() { fr.Merge(other) })
}

func TestSaveToFile(t *testing.T) {
	testcases := []struct {
		name                    string
		marshalIndentPatchError error
		writeFilePatchError     error
		panics                  bool
	}{
		{"marshal fails", fmt.Errorf(""), nil, true},
		{"write fails", nil, fmt.Errorf(""), true},
		{"succeeds", nil, nil, false},
	}
	patches := gomonkey.NewPatches()
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			marshalIndentPatch := func(any, string, string) ([]byte, error) {
				return nil, tc.marshalIndentPatchError
			}
			patches.ApplyFunc(json.MarshalIndent, marshalIndentPatch)
			defer func() { patches.Reset() }()
			writeFilePatch := func(string, []byte, os.FileMode) error {
				return tc.writeFilePatchError
			}
			patches.ApplyFunc(os.WriteFile, writeFilePatch)
			fr := fullResult{}
			var assertFunc func(assert.TestingT, assert.PanicTestFunc, ...any) bool
			if tc.panics {
				assertFunc = assert.Panics
			} else {
				assertFunc = assert.NotPanics
			}
			assertFunc(t, func() { fr.SaveToFile("") })
		})
	}
}

func TestFullResultUnmarshalJSON(t *testing.T) {
	testcases := []struct {
		name               string
		input              []byte
		expectedFullResult fullResult
		assertError        func(assert.TestingT, any, ...any) bool
	}{
		{"No error", []byte(`{"Result":{"1":{}}}`), fullResult{1: yearResult{}}, assert.Nil},
		{"Invalid bytes", []byte("apple"), fullResult{}, assert.NotNil},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			fr := fullResult{}
			err := fr.UnmarshalJSON(tc.input)
			assert.Equal(t, tc.expectedFullResult, fr)
			tc.assertError(t, err)
		})
	}
}

func TestParseBenchmarkResult(t *testing.T) {
	testcases := []struct {
		name                string
		fileContent         []byte
		expecteddFullResult FullResult
	}{
		{"empty file", []byte(""), &fullResult{}},
		{"random content", []byte("random content"), &fullResult{}},
		{"one package", []byte("pkg: github.com/taskat/aoc/internal/years/2026/01"), &fullResult{2026: yearResult{1: dayResult{}}}},
		{"multiple packages", []byte("pkg: github.com/taskat/aoc/internal/years/2026/01\npkg: github.com/taskat/aoc/internal/years/2026/02"), &fullResult{2026: yearResult{1: dayResult{}, 2: dayResult{}}}},
	}
	patches := gomonkey.NewPatches()
	defer func() { patches.Reset() }()
	patches.ApplyFunc(parsePackageResult, func([]string, DayResult) int { return 0 })
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			readFilePatch := func(string) ([]byte, error) {
				return tc.fileContent, nil
			}
			patches.ApplyFunc(os.ReadFile, readFilePatch)
			actualFullResult := ParseBenchmarkResult("")
			assert.Equal(t, tc.expecteddFullResult, actualFullResult)
		})
	}
	// test for panic
	patches.ApplyFunc(os.ReadFile, func(string) ([]byte, error) { return nil, fmt.Errorf("") })
	assert.Panics(t, func() { ParseBenchmarkResult("") })
}

func TestParsePackageResult(t *testing.T) {
	testcases := []struct {
		name                        string
		lines                       []string
		dayResult                   DayResult
		expectedNumberOfLinesParsed int
		expectedDayResult           DayResult
	}{
		{"empty lines", nil, dayResult{}, 0, dayResult{}},
		{"skip all lines", []string{"skip"}, dayResult{}, 1, dayResult{}},
		{"return after PASS", []string{"skip", "PASS", "unprocessed"}, dayResult{}, 1, dayResult{}},
		{"skip incomplete line", []string{"Benchmark"}, dayResult{}, 1, dayResult{}},
		{"fail to parse result", []string{"Benchmark_Day_1_Part1 data failure ns/op"}, dayResult{}, 1, dayResult{}},
		{"parse one result", []string{"Benchmark_Day_1_Part1 data 1000 ns/op"}, dayResult{1: &times{t: []int{}}}, 1, dayResult{1: &times{t: []int{1000}}}},
		{
			"parse multiple result",
			[]string{"Benchmark_Day_1_Part1 data 1000 ns/op", "Benchmark_Day_1_Part2 data 2000 ns/op"},
			dayResult{1: &times{t: []int{}}, 2: &times{t: []int{}}},
			2,
			dayResult{1: &times{t: []int{1000}}, 2: &times{t: []int{2000}}},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			actualNumberOfLinesParsed := parsePackageResult(tc.lines, tc.dayResult)
			assert.Equal(t, tc.expectedNumberOfLinesParsed, actualNumberOfLinesParsed)
			assert.Equal(t, tc.expectedDayResult, tc.dayResult)
		})
	}
	// test for panic
	lines := []string{"pkg: "}
	assert.Panics(t, func() { parsePackageResult(lines, dayResult{}) })
}

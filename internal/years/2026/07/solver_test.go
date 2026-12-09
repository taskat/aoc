package day07

import (
	"testing"

	"github.com/taskat/aoc/cmd/main/config"
	"github.com/taskat/aoc/internal/years/2026/days"

	"github.com/stretchr/testify/assert"
)

// Test_Day_07_Part1 tests the day 07 solver for part 1
func Test_Day_07_Part1(t *testing.T) {
	testCases := []struct {
		name          string
		input         config.InputType
		expectedValue string
		hyperParams   []string
	}{
		{"Test 1", config.TestInput(1), "10185,13797", nil},
		{"Test 11", config.TestInput(11), "19811,18879", nil},
		{"Real", config.RealInput{}, "17517,15487", nil},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.NewConfig(days.Year, day, 1, tc.input, tc.hyperParams...)
			solver := &Solver{}
			solver.AddHyperParams(tc.hyperParams...)
			solution := solver.SolvePart1(cfg.ReadInputFile())
			assert.Equal(t, tc.expectedValue, solution)
		})
	}
}

// Benchmark_Day_07_Part1 benchmarks the day 07 solver for part 1
func Benchmark_Day_07_Part1(b *testing.B) {
	cfg := config.NewConfig(days.Year, day, 1, config.RealInput{})
	solver := &Solver{}
	solver.AddHyperParams(cfg.GetHyperParams()...)
	input := cfg.ReadInputFile()
	for b.Loop() {
		solver.SolvePart1(input)
	}
}

// Test_Day_07_Part2 tests the day 07 solver for part 2
func Test_Day_07_Part2(t *testing.T) {
	testCases := []struct {
		name          string
		input         config.InputType
		expectedValue string
		hyperParams   []string
	}{
		{"Test 2", config.TestInput(2), "1,2", nil},
		{"Test 3", config.TestInput(3), "1,2", nil},
		{"Test 4", config.TestInput(4), "1,2", nil},
		{"Test 5", config.TestInput(5), "1,2", nil},
		{"Test 6", config.TestInput(6), "2,4", nil},
		{"Test 7", config.TestInput(7), "2,3", nil},
		{"Test 8", config.TestInput(8), "1,2", nil},
		{"Test 9", config.TestInput(9), "X not found", nil},
		{"Test 11", config.TestInput(11), "16335,17193", nil},
		{"Real", config.RealInput{}, "15699,13150", nil},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.NewConfig(days.Year, day, 2, tc.input, tc.hyperParams...)
			solver := &Solver{}
			solver.AddHyperParams(tc.hyperParams...)
			solution := solver.SolvePart2(cfg.ReadInputFile())
			assert.Equal(t, tc.expectedValue, solution)
		})
	}
}

// Benchmark_Day_07_Part2 benchmarks the day 07 solver for part 2
func Benchmark_Day_07_Part2(b *testing.B) {
	cfg := config.NewConfig(days.Year, day, 2, config.RealInput{})
	solver := &Solver{}
	solver.AddHyperParams(cfg.GetHyperParams()...)
	input := cfg.ReadInputFile()
	for b.Loop() {
		solver.SolvePart2(input)
	}
}

package day03

import (
	"testing"

	"github.com/taskat/aoc/cmd/main/config"
	"github.com/taskat/aoc/internal/years/2026/days"

	"github.com/stretchr/testify/assert"
)

// Test_Day_03_Part1 tests the day 03 solver for part 1
func Test_Day_03_Part1(t *testing.T) {
	testCases := []struct {
		name          string
		input         config.InputType
		expectedValue string
		hyperParams   []string
	}{
		{"Test 1", config.TestInput(1), "1", nil},
		{"Test 2", config.TestInput(2), "1", nil},
		{"Test 3", config.TestInput(3), "1", nil},
		{"Test 4", config.TestInput(4), "1", nil},
		{"Test 5", config.TestInput(5), "2", nil},
		{"Test 6", config.TestInput(6), "2", nil},
		{"Test 7", config.TestInput(7), "2", nil},
		{"Test 8", config.TestInput(8), "2", nil},
		{"Test 9", config.TestInput(9), "5", nil},
		{"Test 10", config.TestInput(10), "30", nil},
		{"Real", config.RealInput{}, "377", nil},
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

// Benchmark_Day_03_Part1 benchmarks the day 03 solver for part 1
func Benchmark_Day_03_Part1(b *testing.B) {
	cfg := config.NewConfig(days.Year, day, 1, config.RealInput{})
	solver := &Solver{}
	solver.AddHyperParams(cfg.GetHyperParams()...)
	input := cfg.ReadInputFile()
	for b.Loop() {
		solver.SolvePart1(input)
	}
}

// Test_Day_03_Part2 tests the day 03 solver for part 2
func Test_Day_03_Part2(t *testing.T) {
	testCases := []struct {
		name          string
		input         config.InputType
		expectedValue string
		hyperParams   []string
	}{
		{"Test 1", config.TestInput(1), "1", nil},
		{"Test 4", config.TestInput(4), "5", nil},
		{"Test 9", config.TestInput(9), "6", nil},
		{"Test 11", config.TestInput(11), "1", nil},
		{"Test 12", config.TestInput(12), "1", nil},
		{"Test 13", config.TestInput(13), "1", nil},
		{"Test 14", config.TestInput(14), "6", nil},
		{"Test 15", config.TestInput(15), "196", nil},
		{"Real", config.RealInput{}, "1773", nil},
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

// Benchmark_Day_03_Part2 benchmarks the day 03 solver for part 2
func Benchmark_Day_03_Part2(b *testing.B) {
	cfg := config.NewConfig(days.Year, day, 2, config.RealInput{})
	solver := &Solver{}
	solver.AddHyperParams(cfg.GetHyperParams()...)
	input := cfg.ReadInputFile()
	for b.Loop() {
		solver.SolvePart2(input)
	}
}

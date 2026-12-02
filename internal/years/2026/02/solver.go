package day02

import (
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 2

// init registers the solver for day 02
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 02
type Solver struct {
	path string
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.path = lines[0]
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	current := 'r'
	totalDistance := 0
	for _, r := range s.path {
		totalDistance += distance(current, r)
		current = r
	}
	return stringutils.Itoa(totalDistance)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

func distance(current, next rune) int {
	order := []rune("roygbv")
	isRune := func(goal rune) func(rune) bool {
		return func(r rune) bool {
			return r == goal
		}
	}
	currentIndex := slices.FindIndex(order, isRune(current))
	nextIndex := slices.FindIndex(order, isRune(next))
	offset := 0
	if nextIndex <= currentIndex {
		offset = len(order)
	}
	return nextIndex + offset - currentIndex
}

package day02

import (
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/maps"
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
	waypoints []rune
	path      string
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {
	if len(params) == 0 {
		s.waypoints = []rune("roygbv")
		return
	}
	s.waypoints = []rune(params[0])
}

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
		totalDistance += s.distance(current, r)
		current = r
	}
	return stringutils.Itoa(totalDistance)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	occurences := maps.Occurrences([]rune(s.path))
	start := 'r'
	current := start
	currentIndex := slices.FindIndex(s.waypoints, func(r rune) bool { return r == current })
	nextIndex := func() int {
		return (currentIndex + len(s.waypoints) - 1) % len(s.waypoints)
	}
	totalDistance := 0
	prev := current
	for {
		if occurences[current] > 0 {
			totalDistance += s.distance(prev, current)
			totalDistance += len(s.waypoints) * (occurences[current] - 1)
			prev = current
		}
		currentIndex = nextIndex()
		current = s.waypoints[currentIndex]
		if current == start {
			break
		}
	}
	return stringutils.Itoa(totalDistance)
}

func (s Solver) distance(current, next rune) int {
	isRune := func(goal rune) func(rune) bool {
		return func(r rune) bool {
			return r == goal
		}
	}
	currentIndex := slices.FindIndex(s.waypoints, isRune(current))
	nextIndex := slices.FindIndex(s.waypoints, isRune(next))
	offset := 0
	if nextIndex <= currentIndex {
		offset = len(s.waypoints)
	}
	result := nextIndex + offset - currentIndex
	return result
}

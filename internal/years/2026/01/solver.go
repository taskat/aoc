package day01

import (
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/intutils"
	"github.com/taskat/aoc/pkg/utils/maps"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 1

// init registers the solver for day 01
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 01
type Solver struct {
	ids []int
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.ids = slices.Map(lines, stringutils.Atoi)
}

func (s *Solver) solve(lines []string, less func(int, int) bool) string {
	s.parse(lines)
	occurences := maps.Occurrences(s.ids)
	keys := maps.Keys(occurences)
	slices.Sort(keys, func(i, j int) bool { return less(occurences[i], occurences[j]) })
	commons := keys[:3]
	result := slices.Product(commons)
	return stringutils.Itoa(result)
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	return s.solve(lines, intutils.Gt)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return s.solve(lines, intutils.Lt)
}

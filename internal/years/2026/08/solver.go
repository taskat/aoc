package day08

import (
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 8

// init registers the solver for day 08
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 08
type Solver struct {
	p password
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	sep := ": "
	parts := strings.Split(lines[0], sep)
	seed := parts[1]
	parts = strings.Split(lines[1], sep)
	start := stringutils.Atoi(parts[1])
	parts = strings.Split(lines[2], sep)
	length := stringutils.Atoi(parts[1])
	s.p = password{seed: seed, start: start, length: length}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	return s.p.generate()
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

type password struct {
	seed   string
	start  int
	length int
}

func (p password) generate() string {
	goalLength := p.start + p.length
	current := p.seed
	for i := 0; len(current) < goalLength; i++ {
		sub := current[i : 2*i+1]
		current += stringutils.Reverse(sub)
	}
	return current[p.start-1 : p.start+p.length-1]
}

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
	s.p = password{seed: seed, start: start - 1, length: length}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	return s.p.findBackward(0)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	offset := 100_000_000_000_000
	return s.p.findBackward(offset)
}

type password struct {
	seed   string
	start  int
	length int
}

func (p password) findBackward(offset int) string {
	password := make([]rune, p.length)
	for i := range p.length {
		idx := offset + p.start + i
		password[i] = p.findNthChar(idx)
	}
	return string(password)
}

func (p password) findNthChar(n int) rune {
	steps, fullLength := p.getFirstStepForIndex(n)
	if steps == 0 {
		return rune(p.seed[n])
	}
	diff := fullLength - n - 1
	return p.findNthChar(steps + diff - 1)
}

func (p password) getFirstStepForIndex(index int) (int, int) {
	current := len(p.seed)
	var steps = 0
	for current <= index {
		steps++
		current += steps
	}
	return steps, current
}

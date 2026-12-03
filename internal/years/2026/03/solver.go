package day03

import (
	"slices"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 3
const tree = '#'

// init registers the solver for day 03
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 03
type Solver struct {
	treesByRow map[int][]int
	treesByCol map[int][]int
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.treesByRow = make(map[int][]int)
	s.treesByCol = make(map[int][]int)
	for i, line := range lines {
		for j, r := range line {
			if r == tree {
				s.treesByRow[i] = append(s.treesByRow[i], j)
				s.treesByCol[j] = append(s.treesByCol[j], i)
			}
		}
	}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	squares := 0
	for i, trees := range s.treesByRow {
		for j, treeCol := range trees {
			for j2 := j + 1; j2 < len(trees); j2++ {
				treeCol2 := trees[j2]
				nextRow := s.treesByRow[i+treeCol2-treeCol]
				if slices.Contains(nextRow, treeCol) && slices.Contains(nextRow, treeCol2) {
					squares++
				}
			}
		}
	}
	return stringutils.Itoa(squares)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	squares := 0
	for i, trees := range s.treesByRow {
		for _, j := range trees {
			for i2, trees2 := range s.treesByRow {
				if i2 < i {
					continue
				}
				for _, j2 := range trees2 {
					if j2 <= j {
						continue
					}
					if !slices.Contains(s.treesByRow[i2], j2) {
						continue
					}
					diffX := j2 - j
					diffY := i2 - i
					i3 := i + diffX
					j3 := j - diffY
					i4 := i2 + diffX
					j4 := j2 - diffY
					if slices.Contains(s.treesByRow[i3], j3) && slices.Contains(s.treesByRow[i4], j4) {
						squares++
					}
				}
			}
		}
	}
	return stringutils.Itoa(squares)
}

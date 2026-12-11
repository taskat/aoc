package day09

import (
	"fmt"
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
	"github.com/taskat/aoc/pkg/utils/types/coordinate"
)

// day is the day of the solver
const day = 9

var (
	times = map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	empty           = '.'
	rightConnection = "-FL"
	leftConnection  = "-7J"
	upConnection    = "|LJ"
	downConnection  = "|F7"
)

// init registers the solver for day 09
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 09
type Solver struct {
	b board
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.b = board(slices.Map(lines, func(line string) []rune { return []rune(line) }))
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	s.b.deduce()
	time := s.b.timeToPrint()
	return stringutils.Itoa(time)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

type board [][]rune

func (b board) deduce() {
	deducted := -1
	for deducted != 0 {
		deducted = 0
		deducted += b.onlyTwoNeighbors()
	}
}

func (b board) deductFromNeighbors(i, j int) (rune, bool) {
	up := b.getConnectionPoint(i-1, j, coordinate.Up())
	left := b.getConnectionPoint(i, j-1, coordinate.Left())
	right := b.getConnectionPoint(i, j+1, coordinate.Right())
	down := b.getConnectionPoint(i+1, j, coordinate.Down())
	if (up == must && down == must) || (left == wall && right == wall) {
		return '|', true
	}
	if (up == must && left == must) || (down == wall && right == wall) {
		return 'J', true
	}
	if (up == must && right == must) || (down == wall && left == wall) {
		return 'L', true
	}
	if (down == must && left == must) || (up == wall && right == wall) {
		return '7', true
	}
	if (down == must && right == must) || (up == wall && left == wall) {
		return 'F', true
	}
	if (left == must && right == must) || (up == wall && down == wall) {
		return '-', true
	}
	return '.', false
}

func (b board) getConnectionPoint(i, j int, incomingDir coordinate.Direction) connectionPoint {
	if i < 0 || i >= len(b) || j < 0 || j >= len(b[0]) || b[i][j] == '#' {
		return wall
	}
	if b[i][j] == empty {
		return unknown
	}
	current := string(b[i][j])
	switch incomingDir {
	case coordinate.Up():
		if strings.Contains(downConnection, current) {
			return must
		}
		return wall
	case coordinate.Left():
		if strings.Contains(rightConnection, current) {
			return must
		}
		return wall
	case coordinate.Right():
		if strings.Contains(leftConnection, current) {
			return must
		}
		return wall
	case coordinate.Down():
		if strings.Contains(upConnection, current) {
			return must
		}
		return wall
	}
	panic("impossible connection point")
}

func (b board) onlyTwoNeighbors() int {
	deducted := 0
	for i, row := range b {
		for j, r := range row {
			if r != '.' {
				continue
			}
			newTrace, ok := b.deductFromNeighbors(i, j)
			if ok {
				b[i][j] = newTrace
				deducted++
			}
		}
	}
	return deducted
}

func (board) positionFactor(i, j int) int {
	return 1 + i + 1000*j
}

func (b board) print() {
	for _, row := range b {
		fmt.Println(string(row))
	}
	fmt.Println("=============================")
}

func (b board) timeToPrint() int {
	fulltime := 0
	for i, row := range b {
		for j, r := range row {
			fulltime += times[r] * b.positionFactor(i, j)
		}
	}
	return fulltime
}

type connectionPoint int

const (
	wall connectionPoint = iota
	unknown
	must
)

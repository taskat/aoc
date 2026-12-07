package day07

import (
	"fmt"
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/types/coordinate"
)

// day is the day of the solver
const day = 7

// init registers the solver for day 07
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 07
type Solver struct {
	locations map[string]coordinate.Coordinate2D[int]
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.locations = make(map[string]coordinate.Coordinate2D[int], len(lines))
	removeLine := func(i *int) {
		lines = append(lines[:*i], lines[*i+1:]...)
		*i--
	}
	for len(lines) > 0 {
		oldLength := len(lines)
		for i := 0; i < len(lines); i++ {
			line := lines[i]
			var location string
			var x, y int
			switch {
			case strings.Contains(line, "is at"):
				_, err := fmt.Sscanf(line, "%s is at %d,%d", &location, &x, &y)
				if err != nil {
					panic("cannot parse line:" + err.Error())
				}
				s.locations[location] = coordinate.NewCoordinate2D(x, y)
				removeLine(&i)
			case strings.Contains(line, " from "):
				var origin string
				_, err := fmt.Sscanf(line, "%s is %d,%d from %s", &location, &x, &y, &origin)
				if err != nil {
					panic("cannot parse line:" + err.Error())
				}
				if loc, ok := s.locations[origin]; ok {
					newCoord := loc.Add(coordinate.NewCoordinate2D(x, y))
					s.locations[location] = newCoord
					removeLine(&i)
				}
			case strings.Contains(line, " between "):
				var a, b string
				_, err := fmt.Sscanf(line, "%s is between %s and %s", &location, &a, &b)
				if err != nil {
					panic("cannot parse line:" + err.Error())
				}
				aLoc, aOk := s.locations[a]
				bLoc, bOk := s.locations[b]
				if aOk && bOk {
					newX := (aLoc.X + bLoc.X) / 2
					newY := (aLoc.Y + bLoc.Y) / 2
					s.locations[location] = coordinate.NewCoordinate2D(newX, newY)
					removeLine(&i)
				}
			}
		}
		if oldLength == len(lines) {
			break
		}
	}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	location := s.locations["SHOVEL"]
	return fmt.Sprintf("%d,%d", location.X, location.Y)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

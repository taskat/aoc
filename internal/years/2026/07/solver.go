package day07

import (
	"fmt"
	"strings"

	"github.com/draffensperger/golp"
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/containers/set"
	"github.com/taskat/aoc/pkg/utils/slices"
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
	exacts    []exact
	relatives []relative
	betweens  []between
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

func (s Solver) allLocations() map[string]int {
	set := set.New[string]()
	for _, exact := range s.exacts {
		set.Add(exact.location)
	}
	for _, relative := range s.relatives {
		set.Add(relative.location)
		set.Add(relative.origin)
	}
	for _, between := range s.betweens {
		set.Add(between.location)
		set.Add(between.a)
		set.Add(between.b)
	}
	locations := set.ToSlice()
	indices := slices.Map_i(locations, func(s string, i int) int { return i })
	return slices.ToMap(locations, indices)
}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	exactLines, relativeLines, betweenLines := splitLines(lines)
	s.exacts = make([]exact, 0, len(exactLines))
	for _, exact := range exactLines {
		s.exacts = append(s.exacts, s.parseExact(exact))
	}
	s.relatives = make([]relative, 0, len(relativeLines))
	for _, relative := range relativeLines {
		s.relatives = append(s.relatives, s.parseRelative(relative))
	}
	s.betweens = make([]between, 0, len(betweenLines))
	for _, between := range betweenLines {
		s.betweens = append(s.betweens, s.parseBetween(between))
	}
}

func (s *Solver) parseExact(line string) exact {
	var location string
	var x, y int
	_, err := fmt.Sscanf(line, "%s is at %d,%d", &location, &x, &y)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	return exact{location: location, coord: coordinate.NewCoordinate2D(x, y)}
}

func (s *Solver) parseRelative(line string) relative {
	var location, origin string
	var x, y int
	_, err := fmt.Sscanf(line, "%s is %d,%d from %s", &location, &x, &y, &origin)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	offset := coordinate.NewCoordinate2D(x, y)
	return relative{location: location, origin: origin, offset: offset}

}

func (s *Solver) parseBetween(line string) between {
	var location, a, b string
	_, err := fmt.Sscanf(line, "%s is between %s and %s", &location, &a, &b)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	return between{location: location, a: a, b: b}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	// location := s.locations["SHOVEL"]
	location := coordinate.NewCoordinate2D(0, 0)
	return fmt.Sprintf("%d,%d", location.X, location.Y)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	allLocation := s.allLocations()
	rows := len(lines)
	cols := len(allLocation)
	xLp := golp.NewLP(rows, cols)
	yLp := golp.NewLP(rows, cols)
	for _, exact := range s.exacts {
		locIndex := allLocation[exact.location]
		coefficients := make([]float64, cols)
		coefficients[locIndex] = 1
		err := xLp.AddConstraint(coefficients, golp.EQ, float64(exact.coord.X))
		if err != nil {
			panic(err)
		}
		coefficients = make([]float64, cols)
		coefficients[locIndex] = 1
		err = yLp.AddConstraint(coefficients, golp.EQ, float64(exact.coord.Y))
		if err != nil {
			panic(err)
		}
	}
	for _, relative := range s.relatives {
		locIndex := allLocation[relative.location]
		originIndex := allLocation[relative.origin]
		coefficients := make([]float64, cols)
		coefficients[locIndex] = -1
		coefficients[originIndex] = 1
		err := xLp.AddConstraint(coefficients, golp.EQ, float64(relative.offset.X))
		if err != nil {
			panic(err)
		}
		coefficients = make([]float64, cols)
		coefficients[locIndex] = -1
		coefficients[originIndex] = 1
		err = yLp.AddConstraint(coefficients, golp.EQ, float64(relative.offset.Y))
		if err != nil {
			panic(err)
		}
	}
	for _, between := range s.betweens {
		locIndex := allLocation[between.location]
		aIndex := allLocation[between.a]
		bIndex := allLocation[between.b]
		coefficients := make([]float64, cols)
		coefficients[locIndex] = -2
		coefficients[aIndex] = 1
		coefficients[bIndex] = 1
		err := xLp.AddConstraint(coefficients, golp.EQ, 0)
		if err != nil {
			panic(err)
		}
		coefficients = make([]float64, cols)
		coefficients[locIndex] = -2
		coefficients[aIndex] = 1
		coefficients[bIndex] = 1
		err = yLp.AddConstraint(coefficients, golp.EQ, 0)
		if err != nil {
			panic(err)
		}
	}
	xIndex := allLocation["X"]
	xLp.SetInt(xIndex, true)
	yLp.SetInt(xIndex, true)
	xObjective := make([]float64, cols)
	xObjective[xIndex] = 1
	xLp.SetObjFn(xObjective)
	xSolution := xLp.Solve()
	if xSolution != golp.OPTIMAL {
		panic("not optimal")
	}
	yObjective := make([]float64, cols)
	yObjective[xIndex] = 1
	yLp.SetObjFn(yObjective)
	ySolution := yLp.Solve()
	if ySolution != golp.OPTIMAL {
		panic("not optimal")
	}
	x := xLp.Objective()
	y := yLp.Objective()
	return fmt.Sprintf("%d,%d", int(x), int(y))
}

func splitLines(lines []string) ([]string, []string, []string) {
	exacts := make([]string, 0)
	relatives := make([]string, 0)
	betweens := make([]string, 0)
	for _, line := range lines {
		switch {
		case strings.Contains(line, "is at"):
			exacts = append(exacts, line)
		case strings.Contains(line, " from "):
			relatives = append(relatives, line)
		case strings.Contains(line, " between "):
			betweens = append(betweens, line)
		}
	}
	return exacts, relatives, betweens
}

type exact struct {
	location string
	coord    coordinate.Coordinate2D[int]
}

type relative struct {
	location string
	origin   string
	offset   coordinate.Coordinate2D[int]
}

type between struct {
	location string
	a        string
	b        string
}

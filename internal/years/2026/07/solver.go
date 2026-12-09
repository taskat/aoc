package day07

import (
	"fmt"
	"strings"

	"github.com/draffensperger/golp"
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/containers/set"
	"github.com/taskat/aoc/pkg/utils/math"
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
	instructions []instruction
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

func (s Solver) allLocations() map[string]int {
	allLocations := set.New[string]()
	for _, instruction := range s.instructions {
		newLocations := instruction.getLocations()
		allLocations = allLocations.Merge(set.FromSlice(newLocations))
	}
	locations := allLocations.ToSlice()
	indices := slices.Map_i(locations, func(s string, i int) int { return i })
	return slices.ToMap(locations, indices)
}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	for _, line := range lines {
		var instruction instruction
		switch {
		case strings.Contains(line, "is at"):
			instruction = exact{}.parse(line)
		case strings.Contains(line, " from "):
			instruction = relative{}.parse(line)
		case strings.Contains(line, " between "):
			instruction = between{}.parse(line)
		}
		s.instructions = append(s.instructions, instruction)
	}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	locations := s.toLocations()
	location := locations["SHOVEL"]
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
	for _, instruction := range s.instructions {
		instruction.addToLpSolver(xLp, yLp, allLocation)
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
	return fmt.Sprintf("%d,%d", math.Round(x), math.Round(y))
}

func (s Solver) toLocations() map[string]coordinate.Coordinate2D[int] {
	locations := make(map[string]coordinate.Coordinate2D[int])
	oldLength := -1
	for oldLength != len(locations) {
		oldLength = len(locations)
		for _, instruction := range s.instructions {
			instruction.updateLocations(locations)
		}
	}
	return locations
}

type exact struct {
	location string
	coord    coordinate.Coordinate2D[int]
}

func (e exact) addToLpSolver(xLp, yLp *golp.LP, allLocations map[string]int) {
	locIndex := allLocations[e.location]
	cols := len(allLocations)
	coefficients := make([]float64, cols)
	coefficients[locIndex] = 1
	addToSolvers(coefficients, xLp, yLp, e.coord)
}

func (e exact) getLocations() []string {
	return []string{e.location}
}

func (exact) parse(line string) instruction {
	var location string
	var x, y int
	_, err := fmt.Sscanf(line, "%s is at %d,%d", &location, &x, &y)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	return exact{location: location, coord: coordinate.NewCoordinate2D(x, y)}
}

func (e exact) updateLocations(locations map[string]coordinate.Coordinate2D[int]) {
	locations[e.location] = e.coord
}

type relative struct {
	location string
	origin   string
	offset   coordinate.Coordinate2D[int]
}

func (r relative) addToLpSolver(xLp, yLp *golp.LP, allLocations map[string]int) {
	locIndex := allLocations[r.location]
	originIndex := allLocations[r.origin]
	cols := len(allLocations)
	coefficients := make([]float64, cols)
	coefficients[locIndex] = 1
	coefficients[originIndex] = -1
	addToSolvers(coefficients, xLp, yLp, r.offset)
}

func (r relative) getLocations() []string {
	return []string{r.location, r.origin}
}

func (relative) parse(line string) instruction {
	var location, origin string
	var x, y int
	_, err := fmt.Sscanf(line, "%s is %d,%d from %s", &location, &x, &y, &origin)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	offset := coordinate.NewCoordinate2D(x, y)
	return relative{location: location, origin: origin, offset: offset}
}

func (r relative) updateLocations(locations map[string]coordinate.Coordinate2D[int]) {
	if loc, ok := locations[r.origin]; ok {
		newCoord := loc.Add(r.offset)
		locations[r.location] = newCoord
	}
}

type between struct {
	location string
	a        string
	b        string
}

func (b between) addToLpSolver(xLp, yLp *golp.LP, allLocations map[string]int) {
	locIndex := allLocations[b.location]
	aIndex := allLocations[b.a]
	bIndex := allLocations[b.b]
	cols := len(allLocations)
	coefficients := make([]float64, cols)
	coefficients[locIndex] = -2
	coefficients[aIndex] = 1
	coefficients[bIndex] = 1
	addToSolvers(coefficients, xLp, yLp, coordinate.NewCoordinate2D(0, 0))
}

func (b between) getLocations() []string {
	return []string{b.location, b.a, b.b}
}

func (between) parse(line string) instruction {
	var location, a, b string
	_, err := fmt.Sscanf(line, "%s is between %s and %s", &location, &a, &b)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	return between{location: location, a: a, b: b}
}

func (b between) updateLocations(locations map[string]coordinate.Coordinate2D[int]) {
	aLoc, aOk := locations[b.a]
	bLoc, bOk := locations[b.b]
	if aOk && bOk {
		newX := (aLoc.X + bLoc.X) / 2
		newY := (aLoc.Y + bLoc.Y) / 2
		locations[b.location] = coordinate.NewCoordinate2D(newX, newY)
	}
}

type instruction interface {
	addToLpSolver(xLp, yLp *golp.LP, allLocations map[string]int)
	getLocations() []string
	parse(line string) instruction
	updateLocations(locations map[string]coordinate.Coordinate2D[int])
}

func addToSolvers(coefficients []float64, xLp, yLp *golp.LP, coord coordinate.Coordinate2D[int]) {
	err := xLp.AddConstraint(coefficients, golp.EQ, float64(coord.X))
	if err != nil {
		panic(err)
	}
	err = yLp.AddConstraint(coefficients, golp.EQ, float64(coord.Y))
	if err != nil {
		panic(err)
	}
}

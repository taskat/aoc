package day10

import (
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/graph"
	"github.com/taskat/aoc/pkg/utils/maps"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
	"github.com/taskat/aoc/pkg/utils/types/coordinate"
)

// day is the day of the solver
const day = 10

// init registers the solver for day 10
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 10
type Solver struct {
	regions []region
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	blocks := slices.Split(lines, stringutils.IsEmpty)
	s.regions = slices.Map(blocks, parseRegion)
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	instructions := slices.Map(s.regions, region.solveSeparately)
	product := slices.Product(instructions)
	return stringutils.Itoa(product)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

type region struct {
	g        *graph.Graph[coordinate.Coordinate2D[int]]
	robots   []coordinate.Coordinate2D[int]
	shelters []coordinate.Coordinate2D[int]
}

func parseRegion(lines []string) region {
	r := region{}
	r.g = graph.New[coordinate.Coordinate2D[int]]()
	r.robots = make([]coordinate.Coordinate2D[int], 0)
	r.shelters = make([]coordinate.Coordinate2D[int], 0)
	for i, line := range lines {
		for j, c := range line {
			id := coordinate.NewCoordinate2D(j, i)
			node := graph.NewBaseNode(id)
			switch c {
			case '#':
				continue
			case '@':
				r.robots = append(r.robots, id)
				r.g.AddNode(node)
			case 'S':
				r.shelters = append(r.shelters, id)
				r.g.AddNode(node)
			case '.':
				r.g.AddNode(node)
			}
		}
	}
	isNeighbors := func(id, other coordinate.Coordinate2D[int]) bool {
		return slices.Contains(maps.Values(id.Neighbors(coordinate.Straights())), other)
	}
	nodes := maps.Keys(r.g.GetNodes())
	for i, node := range nodes {
		for j := i + 1; j < len(nodes); j++ {
			otherNode := nodes[j]
			if isNeighbors(node, otherNode) {
				r.g.AddEdge(node, otherNode, 1)
			}
		}
	}
	return r
}

func (r region) solveSeparately() int {
	instructions := 0
	goal := func(c coordinate.Coordinate2D[int]) bool {
		return slices.Contains(r.shelters, c)
	}
	for _, robot := range r.robots {
		path := r.g.Dijkstra(r.g.GetNode(robot), goal)
		instructions += path.Cost()
	}
	return instructions
}

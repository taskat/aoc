package day06

import (
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/containers/set"
	"github.com/taskat/aoc/pkg/utils/graph"
	"github.com/taskat/aoc/pkg/utils/intutils"
	"github.com/taskat/aoc/pkg/utils/maps"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 6

// init registers the solver for day 06
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 06
type Solver struct {
	g graph.Graph[int]
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

func (s Solver) findCorner() int {
	for _, node := range s.g.GetNodes() {
		if len(node.GetNeighbors()) == 2 {
			return node.Id()
		}
	}
	panic("no corner")
}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.g = *graph.New[int]()
	for _, line := range lines {
		parts := strings.Split(line, "-")
		id := stringutils.Atoi(parts[0])
		neighborParts := strings.Split(parts[1], ",")
		neighbors := slices.Map(neighborParts, stringutils.Atoi)
		s.g.AddNode(graph.NewBaseNode(id))
		for _, neigbhbor := range neighbors {
			s.g.AddNode(graph.NewBaseNode(neigbhbor))
			s.g.AddEdge(id, neigbhbor, 1)
		}
	}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	grid := s.toGrid()
	middleIdx := len(grid) / 2
	middle := grid[middleIdx][middleIdx]
	return stringutils.Itoa(middle)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

func (s Solver) toGrid() [][]int {
	found := set.New[int]()
	size := intutils.Sqrt(len(s.g.GetNodes()))
	grid := make([][]int, size)
	for i := range size {
		grid[i] = make([]int, size)
	}
	addToGrid := func(i, j, value int) {
		grid[i][j] = value
		found.Add(value)
	}
	corner := s.findCorner()
	addToGrid(0, 0, corner)
	neighbors := s.g.GetNode(corner).GetNeighbors()
	neighborSlice := maps.Keys(neighbors)
	addToGrid(0, 1, neighborSlice[0])
	addToGrid(1, 0, neighborSlice[1])
	for diagonal := 1; len(found) != len(s.g.GetNodes()); diagonal++ {
		for i, j := min(diagonal, size-1), max(1, diagonal-size+2); i > 0 && j < size; i, j = i-1, j+1 {
			neighbors1 := set.FromSlice(maps.Keys(s.g.GetNode(grid[i][j-1]).GetNeighbors()))
			neighbors2 := set.FromSlice(maps.Keys(s.g.GetNode(grid[i-1][j]).GetNeighbors()))
			common := neighbors1.Intersect(neighbors2).Subtract(found).ToSlice()
			addToGrid(i, j, common[0])
		}
		if diagonal < size-1 {
			neighbors := set.FromSlice(maps.Keys(s.g.GetNode(grid[diagonal][0]).GetNeighbors()))
			remaining := neighbors.Subtract(found).ToSlice()
			addToGrid(diagonal+1, 0, remaining[0])
			neighbors = set.FromSlice(maps.Keys(s.g.GetNode(grid[0][diagonal]).GetNeighbors()))
			remaining = neighbors.Subtract(found).ToSlice()
			addToGrid(0, diagonal+1, remaining[0])
		}
	}
	return grid
}

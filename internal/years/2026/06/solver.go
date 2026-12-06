package day06

import (
	"fmt"
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/containers/set"
	"github.com/taskat/aoc/pkg/utils/graph"
	"github.com/taskat/aoc/pkg/utils/intutils"
	"github.com/taskat/aoc/pkg/utils/maps"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
	"github.com/taskat/aoc/pkg/utils/types/coordinate"
)

// day is the day of the solver
const day = 6

// init registers the solver for day 06
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 06
type Solver struct {
	g     graph.Graph[int]
	grid  [][]int
	locks map[int]coordinate.Coordinate2D[int]
	goal  int
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {
	if len(params) == 0 {
		params = []string{"47,30", "29,59", "56,35", "2026"}
	}
	s.locks = make(map[int]coordinate.Coordinate2D[int], len(params))
	for paramIdx, param := range params {
		if paramIdx+1 == len(params) {
			s.goal = stringutils.Atoi(param)
			break
		}
		parts := strings.Split(param, ",")
		i := stringutils.Atoi(parts[0])
		j := stringutils.Atoi(parts[1])
		s.locks[paramIdx+1] = coordinate.NewCoordinate2D(j, i)
	}
}

func (s Solver) findCorner() int {
	for _, node := range s.g.GetNodes() {
		if len(node.GetNeighbors()) == 2 {
			return node.Id()
		}
	}
	panic("no corner")
}

func (s *Solver) flipGrid() {
	size := len(s.grid)
	newGrid := make([][]int, size)
	for i := range size {
		newGrid[i] = make([]int, size)
	}
	for i, row := range s.grid {
		for j, id := range row {
			newGrid[j][i] = id
		}
	}
	s.grid = newGrid
}

func (s Solver) getCoord(id int) coordinate.Coordinate2D[int] {
	for i, row := range s.grid {
		for j, candidate := range row {
			if id == candidate {
				return coordinate.NewCoordinate2D(j, i)
			}
		}
	}
	panic("id not found")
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

func (s *Solver) rotateGrid() {
	size := len(s.grid)
	newGrid := make([][]int, size)
	for i := range size {
		newGrid[i] = make([]int, size)
	}
	for i, row := range s.grid {
		for j, id := range row {
			newGrid[size-j-1][i] = id
		}
	}
	s.grid = newGrid
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	s.toGrid()
	middleIdx := len(s.grid) / 2
	middle := s.grid[middleIdx][middleIdx]
	return stringutils.Itoa(middle)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	s.toGrid()
	goalDiff12 := s.locks[1].Sub(s.locks[2])
	goalDiff13 := s.locks[1].Sub(s.locks[3])
	goalDiff23 := s.locks[2].Sub(s.locks[3])
	var offset coordinate.Coordinate2D[int]
	for i := range 8 {
		coord1 := s.getCoord(1)
		coord2 := s.getCoord(2)
		coord3 := s.getCoord(3)
		diff12 := coord1.Sub(coord2)
		diff13 := coord1.Sub(coord3)
		diff23 := coord2.Sub(coord3)
		if diff12.Equal(goalDiff12) && diff13.Equal(goalDiff13) && diff23.Equal(goalDiff23) {
			offset = s.locks[1].Sub(coord1)
			break
		}
		s.rotateGrid()
		if i%4 == 3 {
			s.flipGrid()
		}
	}
	coord := s.getCoord(s.goal).Add(offset)
	return fmt.Sprintf("%d,%d", coord.Y, coord.X)
}

func (s *Solver) toGrid() {
	found := set.New[int]()
	size := intutils.Sqrt(len(s.g.GetNodes()))
	s.grid = make([][]int, size)
	for i := range size {
		s.grid[i] = make([]int, size)
	}
	addToGrid := func(i, j, value int) {
		s.grid[i][j] = value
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
			neighbors1 := set.FromSlice(maps.Keys(s.g.GetNode(s.grid[i][j-1]).GetNeighbors()))
			neighbors2 := set.FromSlice(maps.Keys(s.g.GetNode(s.grid[i-1][j]).GetNeighbors()))
			common := neighbors1.Intersect(neighbors2).Subtract(found).ToSlice()
			addToGrid(i, j, common[0])
		}
		if diagonal < size-1 {
			neighbors := set.FromSlice(maps.Keys(s.g.GetNode(s.grid[diagonal][0]).GetNeighbors()))
			remaining := neighbors.Subtract(found).ToSlice()
			addToGrid(diagonal+1, 0, remaining[0])
			neighbors = set.FromSlice(maps.Keys(s.g.GetNode(s.grid[0][diagonal]).GetNeighbors()))
			remaining = neighbors.Subtract(found).ToSlice()
			addToGrid(0, diagonal+1, remaining[0])
		}
	}
}

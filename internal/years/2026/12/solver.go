package day12

import (
	"fmt"
	"math"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/graph"
	"github.com/taskat/aoc/pkg/utils/maps"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
	"github.com/taskat/aoc/pkg/utils/types/coordinate"
)

// day is the day of the solver
const day = 12

// init registers the solver for day 12
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 12
type Solver struct {
	blocks map[rune]block
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.blocks = make(map[rune]block)
	parts := slices.Split_i(lines, func(s string, i int) bool {
		return stringutils.IsEmpty(s) && stringutils.IsEmpty(lines[i-1])
	})
	blocks := slices.Map(parts, parseBlock)
	for _, block := range blocks {
		s.blocks[block.id] = block
	}
}

const recursiveExpansions = 8

func (s *Solver) recursiveExpand(expansions int) *graph.Graph[id] {
	prevs := maps.Map(s.blocks, func(r rune, b block) (rune, *graph.Graph[id]) {
		return r, b.mundane
	})
	for i := range expansions {
		expanded := make(map[rune]*graph.Graph[id], len(prevs))
		for room := range prevs {
			expanded[room] = s.blocks[room].recursiveGraph(prevs, i+1)
		}
		prevs = expanded
	}
	return s.blocks['T'].recursiveGraph(prevs, recursiveExpansions+1)
}

func (s *Solver) shortestPath(g *graph.Graph[id]) int {
	width := len(s.blocks['T'].recursive)
	starts := maps.Filter(g.GetNodes(), func(i id, _ graph.Node[id]) bool { return i.isStart(recursiveExpansions) })
	minPath := math.MaxInt
	for _, startNode := range starts {
		path := g.AStar(startNode, func(i id) bool { return i.isGoal(width, recursiveExpansions) }, func(i id) int { return i.heuristicDistance(width) })
		if path.Cost() < minPath && path.IsValid() {
			minPath = path.Cost()
		}
	}
	return minPath
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	g := s.recursiveExpand(recursiveExpansions)
	cost := s.shortestPath(g)
	return stringutils.Itoa(cost)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

type block struct {
	id        rune
	recursive [][]rune
	mundane   *graph.Graph[id]
}

func parseBlock(lines []string) block {
	var id rune
	_, err := fmt.Sscanf(lines[0], `Room "%c":`, &id)
	if err != nil {
		panic(err)
	}
	b := block{id: id, recursive: make([][]rune, len(lines[2]))}
	i := 2
	for ; !stringutils.IsEmpty(lines[i]); i++ {
		b.recursive[i-2] = []rune(lines[i])
	}
	i++
	start := i
	mundane := make([][]rune, len(lines[2]))
	for ; i < len(lines) && !stringutils.IsEmpty(lines[i]); i++ {
		mundane[i-start] = []rune(lines[i])
	}
	g := b.mundaneGraph(mundane)
	g = simplifyGraph(g, len(mundane[0]), len(mundane), 0)
	b.mundane = g
	return b
}

func (b block) mundaneGraph(grid [][]rune) *graph.Graph[id] {
	g := graph.New[id]()
	for i, row := range grid {
		for j, r := range row {
			if r == '#' {
				continue
			}
			coord := coordinate.NewCoordinate2D(j, i)
			newNode := graph.NewBaseNode(id{coord})
			g.AddNode(newNode)
			c1 := coord.Go(coordinate.Up())
			c2 := coord.Go(coordinate.Left())
			if g.HasNode(id{c1}) {
				g.AddEdge(id{c1}, id{coord}, 1)
			}
			if g.HasNode(id{c2}) {
				g.AddEdge(id{c2}, id{coord}, 1)
			}
		}
	}
	return g
}

func (b block) recursiveGraph(prev map[rune]*graph.Graph[id], level int) *graph.Graph[id] {
	expanded := graph.New[id]()
	height, width := len(b.recursive), len(b.recursive[0])
	for i, row := range b.recursive {
		for j, room := range row {
			appendCoord := func(id id) id {
				id[level] = coordinate.NewCoordinate2D(j, i)
				return id
			}
			new := prev[room].Copy(appendCoord)
			expanded.AddGraph(new)
			for id := range new.GetNodes() {
				upperNeighbor, ok := id.upperNeighbor(level, height)
				if ok && id.isTop(level-1) {
					if expanded.HasNode(upperNeighbor) {
						expanded.AddEdge(id, upperNeighbor, 1)
					} else {
						expanded.RemoveNode(upperNeighbor)
					}
				}
				leftNeighbor, ok := id.leftNeighbor(level, width)
				if ok && id.isStart(level-1) {
					if expanded.HasNode(leftNeighbor) {
						expanded.AddEdge(id, leftNeighbor, 1)
					} else {
						expanded.RemoveNode(leftNeighbor)
					}
				}
			}
		}
	}
	return simplifyGraph(expanded, len(b.recursive), len(b.recursive), level)
}

func simplifyGraph(g *graph.Graph[id], width, height, level int) *graph.Graph[id] {
	edgeNodes := maps.ToSlice(g.GetNodes(), func(i id, _ graph.Node[id]) id { return i })
	edgeNodes = slices.Filter(edgeNodes, func(i id) bool { return i.isEdge(width, height, level) })
	simplifiedGraph := graph.New[id]()
	for i, edgeNode := range edgeNodes {
		for j := i + 1; j < len(edgeNodes); j++ {
			isGoal := func(i id) bool { return i == edgeNodes[j] }
			path := g.Dijkstra(g.GetNode(edgeNode), isGoal)
			if !path.IsValid() {
				continue
			}
			simplifiedGraph.AddNode(graph.NewBaseNode(edgeNode))
			simplifiedGraph.AddNode(graph.NewBaseNode(path.LastNode()))
			simplifiedGraph.AddEdge(edgeNode, path.LastNode(), path.Cost())
		}
	}
	return simplifiedGraph
}

type id [recursiveExpansions + 2]coordinate.Coordinate2D[int]

func (i id) checkForAll(constraint func(c coordinate.Coordinate2D[int]) bool, level int) bool {
	for currentLevel, c := range i {
		if currentLevel > level {
			break
		}
		if !constraint(c) {
			return false
		}
	}
	return true
}

func (i id) heuristicDistance(width int) int {
	remaining := 0
	for _, c := range i {
		remaining += width - c.X
	}
	return remaining
}

func (i id) isBottom(height, level int) bool {
	return i.checkForAll(func(c coordinate.Coordinate2D[int]) bool { return c.Y == height-1 }, level)
}

func (i id) isGoal(width, level int) bool {
	return i.checkForAll(func(c coordinate.Coordinate2D[int]) bool { return c.X == width-1 }, level)
}

func (i id) isEdge(width, height, level int) bool {
	return i.isBottom(height, level) || i.isGoal(width, level) || i.isStart(level) || i.isTop(level)
}

func (i id) isStart(level int) bool {
	return i.checkForAll(func(c coordinate.Coordinate2D[int]) bool { return c.X == 0 }, level)
}

func (i id) isTop(level int) bool {
	return i.checkForAll(func(c coordinate.Coordinate2D[int]) bool { return c.Y == 0 }, level)
}

func (i id) upperNeighbor(level, height int) (id, bool) {
	if i[level].Y == 0 {
		return id{}, false
	}
	neighbor := id{}
	for currentLevel := range level {
		neighborX := i[currentLevel].X
		neighborY := height - 1
		neighborCoord := coordinate.NewCoordinate2D(neighborX, neighborY)
		neighbor[currentLevel] = neighborCoord
	}
	nCoord := i[level]
	nCoord.Y--
	neighbor[level] = nCoord
	return neighbor, true
}

func (i id) leftNeighbor(level, width int) (id, bool) {
	if i[level].X == 0 {
		return id{}, false
	}
	neighbor := id{}
	for currentLevel := range level {
		neighborX := width - 1
		neighborY := i[currentLevel].Y
		neighborCoord := coordinate.NewCoordinate2D(neighborX, neighborY)
		neighbor[currentLevel] = neighborCoord
	}
	nCoord := i[level]
	nCoord.X--
	neighbor[level] = nCoord
	return neighbor, true
}

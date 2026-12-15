package day10

import (
	"fmt"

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
	s.parse(lines)
	instructions := slices.Map(s.regions, region.solveBroadcast)
	product := slices.Product(instructions)
	return stringutils.Itoa(product)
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

func (r region) solveBroadcast() int {
	g := graph.New[string]()
	var getNeighbors func(robots []coordinate.Coordinate2D[int]) map[string]int
	getNeighbors = func(robots []coordinate.Coordinate2D[int]) map[string]int {
		neighbors := make(map[string]int, 4)
		for _, dir := range coordinate.Straights() {
			newRobots := make([]coordinate.Coordinate2D[int], len(robots))
			for i, robot := range robots {
				newCoord := robot.Go(dir)
				if r.g.HasNode(newCoord) {
					newRobots[i] = newCoord
				} else {
					newRobots[i] = robot
				}
			}
			newState := newState(newRobots, getNeighbors)
			g.AddNode(&newState)
			neighbors[id(newRobots)] = 1
		}
		return neighbors
	}
	startNode := newState(r.robots, getNeighbors)
	g.AddNode(&startNode)
	goalNode := newState(r.shelters, getNeighbors)
	goal := func(s string) bool {
		return goalNode.Id() == s
	}
	cache := make(map[coordinate.Coordinate2D[int]]int)
	for _, shelter := range r.shelters {
		cache = maps.Merge(cache, r.g.Distances(r.g.GetNode(shelter)))
	}
	heuristic := func(id string) int {
		node := g.GetNode(id)
		worst := 0
		for _, robot := range node.(*state).robots {
			worst = max(worst, cache[robot])
		}
		return worst
	}
	path := g.AStar(&startNode, goal, heuristic)
	return path.Cost()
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

func id(robots []coordinate.Coordinate2D[int]) string {
	return fmt.Sprint(robots)
}

type state struct {
	graph.BaseNode[string]
	getNeighbors func(robots []coordinate.Coordinate2D[int]) map[string]int
	robots       []coordinate.Coordinate2D[int]
}

func newState(robots []coordinate.Coordinate2D[int], getNeighbors func([]coordinate.Coordinate2D[int]) map[string]int) state {
	return state{BaseNode: *graph.NewBaseNode(id(robots)), getNeighbors: getNeighbors, robots: robots}
}

func (s state) GetNeighbors() map[string]int {
	return s.getNeighbors(s.robots)
}

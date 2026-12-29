package graph

import (
	"math"

	"github.com/taskat/aoc/pkg/utils/containers/pq"
	"github.com/taskat/aoc/pkg/utils/containers/set"
)

type pqItem[ID comparable] struct {
	id   ID
	dist int
}

func newPqItem[ID comparable](id ID, dist int) pqItem[ID] {
	return pqItem[ID]{id: id, dist: dist}
}

func (pqi pqItem[ID]) Prio() int {
	return pqi.dist
}

// AllPaths finds all the paths from the start node to the end node
func (g Graph[ID]) AllPaths(start Node[ID], goal func(ID) bool) []Path[ID] {
	if goal(start.Id()) {
		return []Path[ID]{NewPath([]ID{start.Id()}, 0)}
	}
	visited := set.New[ID]()
	visited.Add(start.Id())
	return g.allPaths(start, goal, visited, []ID{start.Id()}, 0, []Path[ID]{})
}

func (g Graph[ID]) allPaths(node Node[ID], goal func(ID) bool, visited set.Set[ID], currentPath []ID, cost int, paths []Path[ID]) []Path[ID] {
	if goal(node.Id()) {
		return append(paths, NewPath(currentPath, cost))
	}
	for neighbor, distance := range node.GetNeighbors() {
		if visited.Contains(neighbor) {
			continue
		}
		visited.Add(neighbor)
		paths = g.allPaths(g.GetNode(neighbor), goal, visited, append(currentPath, neighbor), cost+distance, paths)
		visited.Delete(neighbor)
	}
	return paths
}

// AStar finds the shortest path from the start node to the end node using h as a heuristic function
func (g Graph[ID]) AStar(start Node[ID], goal func(ID) bool, h func(ID) int) Path[ID] {
	if goal(start.Id()) {
		return NewPath([]ID{start.Id()}, 0)
	}
	distances := make(map[ID]int)
	for id := range start.GetNeighbors() {
		distances[id] = math.MaxInt
	}
	distances[start.Id()] = 0
	previous := make(map[ID]ID)
	neighbors := pq.New[pqItem[ID]]()
	for id, distance := range start.GetNeighbors() {
		if id == start.Id() {
			continue
		}
		neighbors.Push(newPqItem(id, distance+h(id)))
		distances[id] = distance
		previous[id] = start.Id()
	}
	visited := set.New[ID]()
	visited.Add(start.Id())
	for neighbors.Len() > 0 {
		next := neighbors.Pop()
		minNodeId := next.id
		if visited.Contains(minNodeId) {
			continue
		}
		visited.Add(minNodeId)
		minDistance := next.dist
		if goal(minNodeId) {
			nodes := []ID{minNodeId}
			for previousNode := previous[minNodeId]; previousNode != start.Id(); previousNode = previous[previousNode] {
				nodes = append([]ID{previousNode}, nodes...)
			}
			nodes = append([]ID{start.Id()}, nodes...)
			return NewPath(nodes, minDistance-h(minNodeId))
		}
		gMin := minDistance - h(minNodeId)
		distances[minNodeId] = gMin
		for node, distance := range g.GetNode(minNodeId).GetNeighbors() {
			newG := gMin + distance
			if old, ok := distances[node]; !visited.Contains(node) && (!ok || newG < old) {
				distances[node] = newG
				previous[node] = minNodeId
				neighbors.Push(newPqItem(node, newG+h(node)))
			}
		}
	}
	return NoPath[ID]()
}

// NodesOfBestPaths finds all the shortest paths from the start node to the end node
func (g Graph[ID]) NodesOfBestPaths(start Node[ID], goal func(ID) bool) []ID {
	if goal(start.Id()) {
		return []ID{start.Id()}
	}
	distances := make(map[ID]int)
	for id := range start.GetNeighbors() {
		distances[id] = math.MaxInt
	}
	distances[start.Id()] = 0
	previous := make(map[ID]ID)
	canReach := make(map[ID][]ID)
	neighbors := make(map[ID]int)
	for id, distance := range start.GetNeighbors() {
		neighbors[id] = distance
		previous[id] = start.Id()
		canReach[id] = []ID{start.Id()}
	}
	visited := set.New[ID]()
	visited.Add(start.Id())
	var goalId ID
	goalFound := false
	for len(neighbors) > 0 {
		var minNodeId ID
		minDistance := math.MaxInt
		for id, distance := range neighbors {
			newDistance := distances[previous[id]] + distance
			if newDistance < minDistance {
				minNodeId = id
				minDistance = newDistance
			}
		}
		if goal(minNodeId) && !goalFound {
			goalId = minNodeId
			goalFound = true
		}
		visited.Add(minNodeId)
		distances[minNodeId] = minDistance
		for node, distance := range g.GetNode(minNodeId).GetNeighbors() {
			if !visited.Contains(node) {
				neighbors[node] = distance
				previous[node] = minNodeId
				canReach[node] = append(canReach[node], minNodeId)
			}
			if visited.Contains(node) && distances[node] == distances[minNodeId]+distance {
				canReach[node] = append(canReach[node], minNodeId)
			}
		}
		delete(neighbors, minNodeId)
	}
	if !goalFound {
		return []ID{}
	}
	nodes := set.New[ID]()
	nodes.Add(goalId)
	previousNodes := canReach[goalId]
	for len(previousNodes) > 0 {
		currentNode := previousNodes[0]
		previousNodes = previousNodes[1:]
		if nodes.Contains(currentNode) {
			continue
		}
		nodes.Add(currentNode)
		if currentNode == start.Id() {
			continue
		}
		currentPrevs := canReach[currentNode]
		previousNodes = append(previousNodes, currentPrevs...)
	}
	return nodes.ToSlice()
}

// Dfs finds the shortest path from the start node to the end node using depth-first search
func (g Graph[ID]) Dfs(start Node[ID], goal func(ID) bool) Path[ID] {
	if goal(start.Id()) {
		return NewPath([]ID{start.Id()}, 0)
	}
	visited := set.New[ID]()
	visited.Add(start.Id())
	return g.dfs(start, goal, visited, []ID{start.Id()}, 0)
}

func (g Graph[ID]) dfs(node Node[ID], goal func(ID) bool, visited set.Set[ID], path []ID, cost int) Path[ID] {
	if goal(node.Id()) {
		return NewPath(path, cost)
	}
	var minPath Path[ID]
	var minCost = math.MaxInt
	for neighbor, distance := range node.GetNeighbors() {
		if visited.Contains(neighbor) {
			continue
		}
		visited.Add(neighbor)
		newPath := g.dfs(g.GetNode(neighbor), goal, visited, append(path, neighbor), cost+distance)
		visited.Delete(neighbor)
		if newPath.Cost() == 0 {
			continue
		}
		if newPath.Cost() < minCost {
			minPath = newPath
			minCost = newPath.Cost()
		}
	}
	return minPath
}

// Distances finds the shortest path from the start node to all other nodes
func (g Graph[ID]) Distances(start Node[ID]) map[ID]int {
	distances := make(map[ID]int)
	for id := range start.GetNeighbors() {
		distances[id] = math.MaxInt
	}
	distances[start.Id()] = 0
	previous := make(map[ID]ID)
	neighbors := make(map[ID]int)
	for id, distance := range start.GetNeighbors() {
		neighbors[id] = distance
		previous[id] = start.Id()
	}
	visited := set.New[ID]()
	visited.Add(start.Id())
	for len(neighbors) > 0 {
		var minNodeId ID
		minDistance := math.MaxInt
		for id, distance := range neighbors {
			newDistance := distances[previous[id]] + distance
			if newDistance < minDistance {
				minNodeId = id
				minDistance = newDistance
			}
		}
		visited.Add(minNodeId)
		distances[minNodeId] = minDistance
		for node, distance := range g.GetNode(minNodeId).GetNeighbors() {
			if !visited.Contains(node) {
				neighbors[node] = distance
				previous[node] = minNodeId
			}
		}
		delete(neighbors, minNodeId)
	}
	return distances
}

// Dijkstra finds the shortest path from the start node to the end node
func (g Graph[ID]) Dijkstra(start Node[ID], goal func(ID) bool) Path[ID] {
	if goal(start.Id()) {
		return NewPath([]ID{start.Id()}, 0)
	}
	distances := make(map[ID]int)
	for id := range start.GetNeighbors() {
		distances[id] = math.MaxInt
	}
	distances[start.Id()] = 0
	previous := make(map[ID]ID)
	neighbors := make(map[ID]int)
	for id, distance := range start.GetNeighbors() {
		if id == start.Id() {
			continue
		}
		neighbors[id] = distance
		previous[id] = start.Id()
	}
	visited := set.New[ID]()
	visited.Add(start.Id())
	for len(neighbors) > 0 {
		var minNodeId ID
		minDistance := math.MaxInt
		for id, distance := range neighbors {
			newDistance := distances[previous[id]] + distance
			if newDistance < minDistance {
				minNodeId = id
				minDistance = newDistance
			}
		}
		if goal(minNodeId) {
			nodes := []ID{minNodeId}
			for previousNode := previous[minNodeId]; previousNode != start.Id(); previousNode = previous[previousNode] {
				nodes = append([]ID{previousNode}, nodes...)
			}
			nodes = append([]ID{start.Id()}, nodes...)
			return NewPath(nodes, minDistance)
		}
		visited.Add(minNodeId)
		distances[minNodeId] = minDistance
		for node, distance := range g.GetNode(minNodeId).GetNeighbors() {
			if !visited.Contains(node) {
				old, ok := neighbors[node]
				if !ok || distances[previous[node]]+old > minDistance+distance {
					neighbors[node] = distance
					previous[node] = minNodeId
				}
			}
		}
		delete(neighbors, minNodeId)
	}
	return NoPath[ID]()
}

// FloydWarshall runs the Floyd-Warshall algorithm and returns the shortest path between any to
// nodes in the graph
func (g *Graph[ID]) FloydWarshall() map[ID]map[ID]int {
	paths := make(map[ID]map[ID]int, len(g.nodes))
	for id, node := range g.nodes {
		distances := make(map[ID]int, len(g.nodes))
		distances[id] = 0
		for otherId := range g.nodes {
			if node.HasNeighbor(otherId) {
				distances[otherId] = node.GetNeighbors()[otherId]
			}
		}
		paths[id] = distances
	}
	for k := range g.nodes {
		for i := range g.nodes {
			for j := range g.nodes {
				ijPath, ijOk := paths[i][j]
				ikPath, ikOk := paths[i][k]
				kjPath, kjOk := paths[k][j]
				if !ikOk || !kjOk {
					continue
				}
				if !ijOk || ijPath > ikPath+kjPath {
					paths[i][j] = ikPath + kjPath
				}
			}
		}
	}
	return paths
}

// HasDirectedCycle checks if the graph has a directed cycle
func (g Graph[ID]) HasDirectedCycle(start Node[ID]) bool {
	visited := set.New[ID]()
	visited.Add(start.Id())
	return g.hasDirectedCycle(start, visited)
}

func (g Graph[ID]) hasDirectedCycle(node Node[ID], visited set.Set[ID]) bool {
	for neighbor := range node.GetNeighbors() {
		if visited.Contains(neighbor) {
			return true
		}
		visited.Add(neighbor)
		hasCycle := g.hasDirectedCycle(g.GetNode(neighbor), visited)
		if hasCycle {
			return true
		}
		visited.Delete(neighbor)
	}
	return false
}

// StartNodes finds all nodes with no incoming edges
func (g Graph[ID]) StartNodes() []ID {
	possibles := set.New[ID]()
	for id := range g.nodes {
		possibles.Add(id)
	}
	for _, node := range g.nodes {
		for neighbor := range node.GetNeighbors() {
			possibles.Delete(neighbor)
		}
	}
	return possibles.ToSlice()
}

// TopologicalOrder returns a topological ordering of the nodes, if exists
func (g Graph[ID]) TopologicalOrder() []ID {
	work := g.Copy(nil)
	order := make([]ID, 0, len(work.nodes))
	startNodes := work.StartNodes()
	for len(startNodes) != 0 {
		nodeId := startNodes[0]
		startNodes = startNodes[1:]
		order = append(order, nodeId)
		node := work.GetNode(nodeId)
		for neighborId := range node.GetNeighbors() {
			work.RemoveDirectedEdge(nodeId, neighborId)
		}
		work.RemoveNode(nodeId)
		if len(startNodes) == 0 {
			startNodes = work.StartNodes()
		}
	}
	if len(work.GetNodes()) != 0 {
		panic("Graph has cycles, no topological order exists")
	}
	return order
}

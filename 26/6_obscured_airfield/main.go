package main

import (
	"aoc/utils"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Graph struct {
	adj map[string][]string // maps IDs to lists of other IDs
}

func ParseAdjLine(line string, g *Graph) {
	vertex, connections, _ := strings.Cut(line, "-")
	edges := strings.Split(connections, ",")

	for _, edge := range edges {
		g.AddEdge(vertex, edge)
	}
}

func InitGraph(lines []string) *Graph {
	graph := &Graph{adj: make(map[string][]string)}

	for _, line := range lines {
		ParseAdjLine(line, graph)
	}
	return graph
}

func (g *Graph) AddEdge(u, v string) {
	g.adj[u] = append(g.adj[u], v)
	g.adj[v] = append(g.adj[v], u)
}

func (g *Graph) String() string {
	if len(g.adj) == 0 {
		return "{}"
	}

	keys := make([]string, 0, len(g.adj))
	for k := range g.adj {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var sb strings.Builder
	for _, node := range keys {
		neighbors := strings.Join(g.adj[node], ", ")
		fmt.Fprintf(&sb, "%s -> [%s]\n", node, neighbors)
	}

	return strings.TrimSuffix(sb.String(), "\n")
}

// The idea here is to find corners of square which will definitionally always have two edges
func (g *Graph) GetCorners() []string {
	vertices := slices.Collect(maps.Keys(g.adj))
	corners := []string{}

	for _, vertex := range vertices {
		if len(g.adj[vertex]) == 2 {
			corners = append(corners, vertex)
		}
	}

	return corners

}

type TravelNode struct {
	ID   string
	dist int
}

type Queue struct {
	items []TravelNode
}

func (q *Queue) Dequeue() TravelNode {
	var zero TravelNode

	// assumes len > 0

	item := q.items[0]
	q.items[0] = zero
	q.items = q.items[1:]
	return item
}

// takes in a graph and a starting node ID
// returns slice of ints representing distances
func BFS(g *Graph, u string) map[string]int {
	visited := map[string]int{u: 0}
	start := TravelNode{ID: u, dist: 0}
	q := &Queue{items: []TravelNode{start}}

	for len(q.items) > 0 {
		cur := q.Dequeue()

		neighbors := g.adj[cur.ID]
		for _, n := range neighbors {
			if _, exists := visited[n]; !exists {
				visited[n] = cur.dist + 1
				travelN := TravelNode{ID: n, dist: cur.dist + 1}
				q.items = append(q.items, travelN) // enqueue
			}
		}
	}

	return visited

}

func partOne(data string) int {
	lines := utils.LineParse(data)
	graph := InitGraph(lines)

	corners := graph.GetCorners()
	fourCornerVisits := make([]map[string]int, 0, 4)
	for _, corner := range corners {
		fourCornerVisits = append(fourCornerVisits, BFS(graph, corner))
	}

	// uniqueVisits := make(map[string]struct{})
	distanceGroups := make(map[int]map[string]int)

	for _, visitList := range fourCornerVisits {
		for node, dist := range visitList {
			if distanceGroups[dist] == nil {
				distanceGroups[dist] = make(map[string]int)
			}

			distanceGroups[dist][node]++
		}
	}

	maxCount := 0
	var maxNode string

	for _, nodes := range distanceGroups {
		for node, count := range nodes {
			if count > maxCount {
				maxCount = count
				maxNode = node
			}
		}

	}

	ret, _ := strconv.Atoi(maxNode)
	return ret
}

func partTwo(data string) int {
	// It seems clear to me we need to do trilateration but can't figure out how to resolve Manhattan grid edge case... moving on for now
	return -1
}

func main() {
	data := utils.FileParse("input.txt")
	ans := partOne(data)
	// ans := partTwo(data)
	fmt.Println(ans)
}

package main

import (
	"aoc/utils"
	"fmt"
	"maps"
	"slices"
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

func partOne(data string) int {
	lines := utils.LineParse(data)
	graph := InitGraph(lines)

	corners := graph.GetCorners()

	return -1
}

func partTwo(data string) int {
	return -1
}

func main() {
	_ = utils.FileParse("input.txt")
	// ans := partOne(data)
	// ans := partTwo(data)
	// fmt.Println(ans)
}

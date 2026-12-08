package main

import (
	"aoc/utils"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type Graph struct {
	adj map[string][]string // maps IDs to lists of other IDs
}

func InitGraph() *Graph {
	return &Graph{adj: make(map[string][]string)}
}

func (g *Graph) AddEdge(u, v string) {
	g.adj[u] = append(g.adj[u], v)
	g.adj[v] = append(g.adj[v], u)
}

// This is using the laf peeling algorithm, hoping we dont get cycles... oh wait it's all square T . T
func (g *Graph) FindCenter() string {
	// 1. sort to find shortest adj list(s)
	lists := slices.Collect(maps.Values(g.adj))

	slices.SortFunc(lists, func(a, b []string) int {
		return cmp.Compare(len(a), len(b))
	})

}

func partOne(data string) int {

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

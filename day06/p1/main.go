package main

import (
	"fmt"
	"strings"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
	"github.com/mbordner/aoc2026/common/graph"
	"github.com/mbordner/aoc2026/common/graph/dijkstra"
)

type nodeData struct {
	id       int
	adjacent []int
}

func main() {
	data := getNodeData("../data.txt")
	g := graph.NewGraph()
	for _, nd := range data {
		n := g.GetNode(nd.id)
		if n == nil {
			n = g.CreateNode(nd.id)
		}
		for _, adjId := range nd.adjacent {
			o := g.GetNode(adjId)
			if o == nil {
				o = g.CreateNode(adjId)
			}
			n.AddEdge(o, 1)
			o.AddEdge(n, 1)
		}
	}
	corners := make(map[*graph.Node]int)
	for _, n := range g.GetNodes() {
		if len(n.GetEdges()) == 2 {
			corners[n] = n.GetID().(int)
		}
	}

	for c := range corners {
		sp := dijkstra.GenerateShortestPaths(g, c)
		c.AddProperty("shortest-paths", sp)
	}

	var centerDistance int

	for c := range corners {
		sp := c.GetProperty("shortest-paths").(dijkstra.ShortestPaths)
		for o := range corners {
			if o.GetID().(int) != c.GetID().(int) {
				_, d := sp.GetShortestPath(o)
				if int(d) > centerDistance {
					centerDistance = int(d)
				}
			}
		}
		break
	}

	centerDistance /= 2

	distCenterCount := make(map[*graph.Node]int)

	for c := range corners {
		sp := c.GetProperty("shortest-paths").(dijkstra.ShortestPaths)
		for _, n := range g.GetNodes() {
			if n.GetID().(int) != c.GetID().(int) {
				_, dist := sp.GetShortestPath(n)
				if int(dist) == centerDistance {
					distCenterCount[n]++
				}
			}
		}
	}

	for n, count := range distCenterCount {
		if count == len(corners) {
			fmt.Println(n.GetID().(int))
		}
	}
}

func getNodeData(filename string) []*nodeData {
	lines := files.MustGetLines(filename)
	data := make([]*nodeData, len(lines))
	for l, line := range lines {
		tokens := strings.Split(line, "-")
		data[l] = &nodeData{id: common.IntVal[int](tokens[0]), adjacent: common.IntVals[int](tokens[1])}
	}
	return data
}

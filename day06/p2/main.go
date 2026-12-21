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

	// add all the nodes and edges to a graph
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

	// find the corners, it will be nodes with edge count of 2
	cornersMap := make(map[*graph.Node]int)
	for _, n := range g.GetNodes() {
		if len(n.GetEdges()) == 2 {
			cornersMap[n] = n.GetID().(int)
		}
	}

	for c := range cornersMap {
		sp := dijkstra.GenerateShortestPaths(g, c)
		// for all the corners, just precalculating the shortest paths in the graph to other nodes
		c.AddProperty("shortest-paths", sp)
	}

	// we will figure out the distance (this is manhattan distance since the edges are all distance 1) from corners
	// to the center
	var centerDistance int
	// here i'll store the corners in a fixed order..
	// 0 i'll say will be at the orign 0,0..
	// 2 index 2 will be index 0's opposite corner
	// 1 and 3 will be randomly picked from the remaining as adjacent corners to index 0
	corners := make([]*graph.Node, 4)

	for c := range cornersMap {
		corners[0] = c
		sp := c.GetProperty("shortest-paths").(dijkstra.ShortestPaths)
		for o := range cornersMap {
			if o.GetID().(int) != c.GetID().(int) {
				_, d := sp.GetShortestPath(o)
				if int(d) > centerDistance { // looking for index 2, it will be the one with the greatest distance
					centerDistance = int(d)
					corners[2] = o
				}
			}
		}
		break
	}

	centerDistance /= 2 // center distance is half the distance from corner 0 to corner 2
	oi := 1
	for c := range cornersMap { // filling in index 1 and 3
		if c.GetID().(int) != corners[0].GetID().(int) && c.GetID().(int) != corners[2].GetID().(int) {
			corners[oi] = c
			oi += 2
		}
	}

	distCenterCount := make(map[*graph.Node]int)

	// count all the nodes that are centerDistance from all the corners
	for c := range cornersMap {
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

	var center *graph.Node

	for n, count := range distCenterCount {
		if count == len(cornersMap) { // this node is center distance from all corners
			center = n
		}
	}

	if center == nil {
		panic("center not found")
	}

	center.AddProperty("shortest-paths", dijkstra.GenerateShortestPaths(g, center))

	// now we have our four corners and center...   c0 && c2 are opposite corners, and c1 && c3 are opposite corners
	fmt.Println(center.GetID().(int), common.MapSlice(corners, func(_ int, n *graph.Node) int { return n.GetID().(int) }))

	// convenience, store the grid rows and columns size
	rows, cols := centerDistance+1, centerDistance+1

	// debugging checking the degree count... wanted to see if all the nodes have all the edges
	degreeCount := make(map[int]int)
	for _, n := range g.GetNodes() {
		edgeCount := len(n.GetEdges())
		if _, exists := degreeCount[edgeCount]; !exists {
			degreeCount[edgeCount] = 0
		}
		degreeCount[edgeCount]++
	}
	fmt.Println(rows, cols, degreeCount)

	// since we assigned our corners, we're going to now fix them to grid positions based on their position
	corners[0].AddProperty("pos", &common.Pos{X: 0, Y: 0})
	corners[1].AddProperty("pos", &common.Pos{X: cols - 1, Y: 0})
	corners[2].AddProperty("pos", &common.Pos{X: cols - 1, Y: rows - 1})
	corners[3].AddProperty("pos", &common.Pos{X: 0, Y: rows - 1})
	// set the center position also
	center.AddProperty("pos", &common.Pos{X: rows / 2, Y: cols / 2})

	fmt.Println(center.GetProperty("pos").(*common.Pos), common.MapSlice(corners, func(_ int, n *graph.Node) *common.Pos { return n.GetProperty("pos").(*common.Pos) }))

	// we want to find node 1, 2, 3 and 2026 so we can transform them
	alignmentNodes := []*graph.Node{g.GetNode(1), g.GetNode(2), g.GetNode(3), g.GetNode(2026)}
	// for each alignment node (and also 2026) we'll calculate the distances from [center,c0,c1,c2,c3]
	alignmentNodeDistances := make([][5]int, len(alignmentNodes))
	for i := range alignmentNodes {
		for j := range 5 {
			var cn *graph.Node
			if j == 0 {
				cn = center
			} else {
				cn = corners[j-1]
			}
			checkSP := cn.GetProperty("shortest-paths").(dijkstra.ShortestPaths)
			_, dis := checkSP.GetShortestPath(alignmentNodes[i])
			alignmentNodeDistances[i][j] = int(dis)
		}
	}

	fmt.Println(alignmentNodeDistances)

	// sanity check, with these 5 distances, we expect to only find 1 node in the whole graph that matches each distance array
	for _, n := range g.GetNodes() {
		nid := n.GetID().(int)
		if nid != 1 && nid != 2 && nid != 3 {
			var distances [5]int
			for j := range 5 {
				var cn *graph.Node
				if j == 0 {
					cn = center
				} else {
					cn = corners[j-1]
				}
				checkSP := cn.GetProperty("shortest-paths").(dijkstra.ShortestPaths)
				_, dis := checkSP.GetShortestPath(n)
				distances[j] = int(dis)
			}
			if distances == alignmentNodeDistances[0] || distances == alignmentNodeDistances[1] || distances == alignmentNodeDistances[2] {
				panic("duplicate shortest paths")
			}
		}
	}

	// naive way to also find the positions across the grid range that match those distances from our
	// 5 known points and assigned positions
	for i := range alignmentNodes {
		an := alignmentNodes[i]
		and := alignmentNodeDistances[i]
	rowsLoop:
		for y := range rows {
			for x := range cols {
				p := common.Pos{X: x, Y: y}
				matched := true
				for j := range 5 {
					var cn *graph.Node
					if j == 0 {
						cn = center
					} else {
						cn = corners[j-1]
					}
					cp := cn.GetProperty("pos").(*common.Pos)
					if cp.Dis(p) != and[j] {
						matched = false
						break
					}
				}
				if matched {
					an.AddProperty("pos", &common.Pos{X: x, Y: y})
					fmt.Println("alignment node:", an.GetID().(int), "pos:", p)
					break rowsLoop
				}
			}
		}
	}

	// we need to transform 1,2 and 3 until they get to these targets.. we can rotate,flip, and since
	// these numbers here are beyond our graph size, i also assume translate the graph
	targets := map[int]common.Pos{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}

	// loop through some transformations until targets align, and when they do transform 2026 for the final coordinate
	for rot := range 4 {
		for _, fx := range []bool{false, true} {
			for _, fy := range []bool{false, true} {
				p1 := *g.GetNode(1).GetProperty("pos").(*common.Pos)
				t1 := p1.Transform(rows, common.TransformOptions{Rotation: rot, FlipX: fx, FlipY: fy})
				opts := common.TransformOptions{
					Rotation:   rot,
					FlipX:      fx,
					FlipY:      fy,
					TranslateX: targets[1].X - t1.X,
					TranslateY: targets[1].Y - t1.Y,
				}

				ok := true
				for id, target := range targets {
					p := *g.GetNode(id).GetProperty("pos").(*common.Pos)
					if p.Transform(rows, opts) != target {
						ok = false
						break
					}
				}

				if ok {
					p2026 := *g.GetNode(2026).GetProperty("pos").(*common.Pos)
					out := p2026.Transform(rows, opts)
					fmt.Printf("2026: %d,%d\n", out.X, out.Y)
					return
				}
			}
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

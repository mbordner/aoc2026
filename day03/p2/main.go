package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/collection"
	"github.com/mbordner/aoc2026/common/files"
)

const (
	tree   = '#'
	ground = '.'
)

func main() {
	fmt.Println(countSquares(getGrid("../data.txt")))
}

func getGrid(filename string) common.Grid {
	return common.ConvertGrid(files.MustGetLines(filename))
}

type GridLines map[common.GridLine][]common.GridLine

func (gl GridLines) Add(vector, line common.GridLine) {
	if _, exists := gl[vector]; !exists {
		gl[vector] = make([]common.GridLine, 0)
	}
	gl[vector] = append(gl[vector], line)
}

func (gl GridLines) LineCount(vector common.GridLine) int {
	if _, exists := gl[vector]; exists {
		return len(gl[vector])
	}
	return 0
}

func (gl GridLines) GetPairs(vector common.GridLine) [][]common.GridLine {
	if _, exists := gl[vector]; exists {
		return common.GetPairSets[common.GridLine](gl[vector])
	}
	return [][]common.GridLine{}
}

func (gl GridLines) GetNonCollinearPairs(vector common.GridLine) [][]common.GridLine {
	pairs := gl.GetPairs(vector)
	candidates := make([][]common.GridLine, 0, len(pairs))
	for _, pair := range pairs {
		l1, l2 := pair[0], pair[1]
		dx, dy := l1.P2.X-l1.P1.X, l1.P2.Y-l1.P1.Y
		dx3, dy3 := l2.P1.X-l1.P1.X, l2.P1.Y-l1.P1.Y
		dx4, dy4 := l2.P2.X-l1.P1.X, l2.P2.Y-l1.P1.Y
		// cross product == 0 when two vectors are parallel/collinear
		// u x v = ux * vy - uy * vx
		cross1 := dx*dy3 - dy*dx3
		cross2 := dx*dy4 - dy*dx4
		if !(cross1 == 0 && cross2 == 0) {
			candidates = append(candidates, pair)
		}
	}
	return candidates
}

func countSquares(g common.Grid) int {
	squares := 0

	locations := make(common.PosContainer)
	rows, cols := g.Dimensions()
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			p := common.Pos{X: x, Y: y}
			if g.Val(p) == tree {
				locations[p] = true
			}
		}
	}
	trees := collection.MapKeys(locations)

	pairs := common.GetPairSets(trees)

	gls := make(GridLines)

	for _, pair := range pairs {
		gl := common.NewGridLine(pair[0], pair[1])
		gls.Add(gl.GridVector(), gl)
	}

	for vector := range gls {
		if gls.LineCount(vector) > 1 {
			candidates := gls.GetNonCollinearPairs(vector)
			for _, pair := range candidates {
				l1, l2 := pair[0], pair[1]
				dx, dy := l1.P2.X-l1.P1.X, l1.P2.Y-l1.P1.Y
				lenSq1 := dx*dx + dy*dy
				dx2, dy2 := l2.P1.X-l1.P1.X, l2.P1.Y-l1.P1.Y
				lenSq2 := dx2*dx2 + dy2*dy2
				// dot product is 0 when two vectors are perpendicular
				// u . v = ux * vx + uy * vy
				dot := dx*dx2 + dy*dy2
				if lenSq1 == lenSq2 && dot == 0 {
					squares++
				}
			}
		}
	}

	return squares / 2
}

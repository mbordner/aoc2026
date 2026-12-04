package main

import (
	"cmp"
	"fmt"
	"slices"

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

func countSquares(g common.Grid) int {
	trees := make(common.PosContainer)
	rows, cols := g.Dimensions()
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			p := common.Pos{X: x, Y: y}
			if g.Val(p) == tree {
				trees[p] = true
			}
		}
	}

	pairs := common.GetPairSets(collection.MapKeys(trees))

	squares := make(common.VisitedState[[4]common.Pos, bool])

	for _, pair := range pairs {
		p1, p2 := pair[0], pair[1]
		dx, dy := p2.X-p1.X, p2.Y-p1.Y

		p3 := common.Pos{X: p1.X + -dy, Y: p1.Y + dx}
		p4 := common.Pos{X: p2.X + -dy, Y: p2.Y + dx}
		// now p3 & p4 would be points that forms lines perpendicular to p1->p2 from p1 and p2, and equal in length
		// check if these trees exist
		if trees.Has(p3) && trees.Has(p4) {
			square := squareKey(p1, p2, p3, p4)
			if !squares.Has(square) {
				squares.Set(square, true)
			}
		}
	}

	return len(squares)
}

func squareKey(a, b, c, d common.Pos) [4]common.Pos {
	pts := []common.Pos{a, b, c, d}
	slices.SortFunc(pts, func(p, q common.Pos) int {
		if p.Y != q.Y {
			return cmp.Compare(p.Y, q.Y)
		}
		return cmp.Compare(p.X, q.X)
	})
	return [4]common.Pos{pts[0], pts[1], pts[2], pts[3]}
}

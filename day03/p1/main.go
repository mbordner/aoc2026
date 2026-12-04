package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common"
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
	squares := 0
	rows, cols := g.Dimensions()
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			p := common.Pos{X: x, Y: y}
			if g.Val(p) == tree {
				for l, j, i := 1, y+1, x+1; j < rows && i < cols; l, j, i = l+1, j+1, i+1 {
					check, above, left := common.Pos{X: i, Y: j}, common.Pos{X: i, Y: j - l}, common.Pos{X: i - l, Y: j}
					if g.Val(check) == tree && g.Val(above) == tree && g.Val(left) == tree {
						squares++
					}
				}
			}
		}
	}
	return squares
}

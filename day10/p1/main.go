package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

const (
	Wall    = '#'
	Robot   = '@'
	Empty   = '.'
	Shelter = 'S'
)

func main() {
	data := getData("../data.txt")
	val := 1
	for _, gd := range data {
		moves := 0
		for robot := range gd.Robots {
			queue := make(common.Queue[common.Pos], 0, gd.Rows*gd.Cols)
			prev := make(common.PreviousState[common.Pos, common.Pos])
			visited := make(common.VisitedState[common.Pos, bool])

			queue.Enqueue(robot)
			visited.Set(robot, true)

			var actions []common.PrevLinkState[common.Pos, common.Pos]

			for !queue.Empty() {
				cur := *(queue.Dequeue())
				if gd.Shelters.Has(cur) {
					actions = prev.GetActions(robot, cur)
					break
				} else {
					for _, d := range common.AdjacentDirs {
						p := cur.Add(d)
						if gd.TraversablePositions.Has(p) && !visited.Has(p) {
							visited.Set(p, true)
							prev.Link(p, cur, d)
							queue.Enqueue(p)
						}
					}
				}
			}

			moves += len(actions)
		}

		val *= moves
	}

	fmt.Println(val)
}

type GridData struct {
	Grid                 common.Grid
	Rows                 int
	Cols                 int
	Robots               common.PosContainer
	Shelters             common.PosContainer
	TraversablePositions common.PosContainer
}

func NewGridData(lines []string) *GridData {
	gd := &GridData{}
	gd.Grid = common.ConvertGrid(lines)
	gd.Robots = make(common.PosContainer)
	for _, p := range gd.Grid.Find(Robot) {
		gd.Robots[p] = true
	}
	gd.Shelters = make(common.PosContainer)
	for _, p := range gd.Grid.Find(Shelter) {
		gd.Shelters[p] = true
	}
	gd.TraversablePositions = make(common.PosContainer)
	gd.Rows, gd.Cols = gd.Grid.Dimensions()
	for r := range gd.Rows {
		for c := range gd.Cols {
			p := common.Pos{Y: r, X: c}
			b := gd.Grid.Val(p)
			if b == Wall {
				gd.TraversablePositions[p] = false
			} else {
				gd.TraversablePositions[p] = true
			}
		}
	}
	return gd
}

func getData(filename string) []*GridData {
	lines := files.MustGetLines(filename)
	cur := make([]string, 0, len(lines))
	grids := make([]*GridData, 0, 5)
	for _, line := range lines {
		if line != "" {
			cur = append(cur, line)
		} else {
			grids = append(grids, NewGridData(cur))
			cur = make([]string, 0, len(lines))
		}
	}
	grids = append(grids, NewGridData(cur))
	return grids
}

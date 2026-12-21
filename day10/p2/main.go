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
	Wall    = '#'
	Robot   = '@'
	Empty   = '.'
	Shelter = 'S'
)

func encode(ps common.Positions) string {
	nums := make([]int, 0, len(ps)*2)
	for _, p := range ps {
		nums = append(nums, p.X)
		nums = append(nums, p.Y)
	}
	return common.StrFromVals[int](nums)
}

func decode(s string) common.Positions {
	nums := common.IntVals[int](s)
	ps := make(common.Positions, 0, len(nums)/2)
	for i := 0; i < len(nums); i += 2 {
		ps = append(ps, common.Pos{X: nums[i], Y: nums[i+1]})
	}
	return ps
}

func sortPositions(ps common.Positions) common.Positions {
	slices.SortFunc(ps, func(i, j common.Pos) int {
		return cmp.Compare(i.X, j.X)
	})
	return ps
}

func main() {
	data := getData("../data.txt")
	val := 1
	for _, gd := range data {

		robots := sortPositions(collection.MapKeys(gd.Robots))
		shelters := sortPositions(collection.MapKeys(gd.Shelters))

		start := encode(robots)
		goal := encode(shelters)

		queue := make(common.Queue[string], 0, gd.Rows*gd.Cols*len(gd.Robots))
		prev := make(common.PreviousState[string, common.Pos])
		visited := make(common.VisitedState[string, bool])

		queue.Enqueue(start)
		visited.Set(start, true)

		var actions []common.PrevLinkState[string, common.Pos]

		for !queue.Empty() {
			curS := *(queue.Dequeue())
			if curS == goal {
				actions = prev.GetActions(start, goal)
				break
			} else {
				cur := decode(curS)
				for _, d := range common.AdjacentDirs {
					next := slices.Clone(cur)
					for ci, cp := range next {
						p := cp.Add(d)
						if gd.TraversablePositions.Has(p) {
							next[ci] = p
						}
					}
					nextS := encode(next)
					if !visited.Has(nextS) {
						visited.Set(nextS, true)
						prev.Link(nextS, curS, d)
						queue.Enqueue(nextS)
					}
				}
			}
		}
		fmt.Println("len actions: ", len(actions))
		val *= len(actions)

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

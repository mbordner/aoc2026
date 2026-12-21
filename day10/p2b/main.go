package main

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/collection"
	"github.com/mbordner/aoc2026/common/files"
	"github.com/mbordner/aoc2026/common/graph/astar"
)

const (
	Wall    = '#'
	Robot   = '@'
	Empty   = '.'
	Shelter = 'S'
)

// AstarMemory implements astar.StateMemory interface and keeps track of
// any internal data while implementing the necessary interface functions for astar.Search.
// We use common.Positions for S(state), string version of S for C(comparable version of state),
// and common.Pos for A(action) (the direction taken to move from state to state, e.g. {Y:0,X:1}).
// Because astar.Search, and this class itself keeps track of states in maps which require
// the keys to be golang comparable types, we can't use our state (common.Positions) which is a
// slice of common.Pos as a comparable.  This is why we convert S to strings for C, and just convert our positions
// to a string version when needed.  This class uses it, and the astar.Search converts states to
// comparables by calling the Convert method.
type AstarMemory struct {
	gridData *GridData
	robots   common.Positions
	shelters common.Positions
	visited  common.VisitedState[string, bool]
}

// InitialState just returns the robot starting positions
func (am *AstarMemory) InitialState() common.Positions {
	return am.robots
}

// HasVisitedState returns if the string(comparable) version of the state Positions has been seen before
func (am *AstarMemory) HasVisitedState(state string) bool {
	return am.visited.Has(state)
}

// SetVisitedState record the comparable version of Positions as being seen
func (am *AstarMemory) SetVisitedState(state string, val bool) {
	am.visited.Set(state, val)
}

// ConvertToComparable converts common.Positions to string so it can be used as a comparable (map keys)
func (am *AstarMemory) ConvertToComparable(state common.Positions) string {
	nums := make([]int, 0, len(state)*2)
	for _, p := range state {
		nums = append(nums, p.X)
		nums = append(nums, p.Y)
	}
	return common.StrFromVals[int](nums)
}

// IsGoalState returns if all of the positions are the shelter locations
func (am *AstarMemory) IsGoalState(state common.Positions) bool {
	for i := range state {
		if state[i] != am.shelters[i] {
			return false
		}
	}
	return true
}

// Heuristic returns the Manhattan distance from each robot's current location to the shelter
func (am *AstarMemory) Heuristic(state common.Positions) int {
	distances := common.MapSlice[common.Pos, int](state, func(i int, p common.Pos) int {
		return am.shelters[i].Dis(state[i])
	})
	return slices.Max(distances)
}

// NextStatesFrom returns an iterable around the neighbor's of each robot's position (in state)
// and yields each next state back to astar.Search to process.
// this is a nice way to pass logic back and forth between our portable algorithm design and the implementation
func (am *AstarMemory) NextStatesFrom(state common.Positions) iter.Seq2[common.Positions, common.Pos] {
	return func(yield func(common.Positions, common.Pos) bool) {
		for _, d := range common.AdjacentDirs {
			next := slices.Clone(state)
			for ci, cp := range next {
				p := cp.Add(d)
				if am.gridData.TraversablePositions.Has(p) {
					next[ci] = p
				}
			}
			if !yield(next, d) {
				return
			}
		}
	}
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

		am := &AstarMemory{
			gridData: gd,
			robots:   sortPositions(collection.MapKeys(gd.Robots)),
			shelters: sortPositions(collection.MapKeys(gd.Shelters)),
			visited:  make(common.VisitedState[string, bool]),
		}
		// Call astar.Search initializing [S,C,A] (state,state comparable,action) as the generic types
		actions := astar.Search[common.Positions, string, common.Pos](am)

		val *= len(actions[1:])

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

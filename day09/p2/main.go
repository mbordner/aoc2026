package main

import (
	"cmp"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

const (
	UL    = 'F'
	UR    = '7'
	LL    = 'L'
	LR    = 'J'
	V     = '|'
	H     = '-'
	Wall  = '#'
	Empty = '.'
)

type ConnectionOrder int

const (
	DU ConnectionOrder = iota
	DR
	DD
	DL
)

type ConnectionOpenState [4]int8
type Trace byte

func (t Trace) String() string {
	return fmt.Sprintf("%c", t)
}

type Traces []Trace

func (ts Traces) String() string {
	s := make([]string, len(ts))
	for i := range ts {
		s[i] = ts[i].String()
	}
	return fmt.Sprintf("[%s]", strings.Join(s, ","))
}

func (ts Traces) Has(t Trace) bool {
	return slices.Contains(ts, t)
}

type EmptyOverlay map[common.Pos]Trace

func (eo EmptyOverlay) Trace(p common.Pos) Trace {
	if t, exists := eo[p]; exists {
		return t
	}
	return Empty
}

func (eo EmptyOverlay) EmptyCount() int {
	count := 0
	for _, t := range eo {
		if t == Empty {
			count++
		}
	}
	return count
}

var (
	// MS represents the "milliseconds" to print a trace used in the score function
	MS = map[Trace]int{
		UL:    5,
		UR:    7,
		LL:    11,
		LR:    13,
		V:     2,
		H:     3,
		Wall:  0,
		Empty: 0,
	}

	// TraceConnectors maps our traces to their available connections
	// e.g. F (UL) connects to right and bottom
	TraceConnectors = map[Trace]ConnectionOpenState{
		UL: {-1, 1, 1, -1},
		UR: {-1, -1, 1, 1},
		LL: {1, 1, -1, -1},
		LR: {1, -1, -1, 1},
		V:  {1, -1, 1, -1},
		H:  {-1, 1, -1, 1},
	}

	// ConnectorsTrace maps our ConnectionOpenState arrays back to the Trace
	ConnectorsTrace map[ConnectionOpenState]Trace

	// ConnectorTraces maps our connection directions
	// e.g. if we want a trace for DU (up) that should be V, LL, LR
	ConnectorTraces map[ConnectionOrder]Traces

	// OppositeDir maps our ConnectionOrder direction number, to the opposite ConnectionOrder
	// e.g. DU should be DD
	OppositeDir map[ConnectionOrder]ConnectionOrder

	graphStats map[*common.Grid]GraphStats
)

type GraphStats struct {
	Rows   int
	Cols   int
	Walls  int
	Traces int
}

func getGraphStats(g common.Grid) GraphStats {
	gp := &g
	if stats, exists := graphStats[gp]; exists {
		return stats
	}
	rows, cols := g.Dimensions()
	walls := g.Find(Wall)
	traces := rows*cols - len(walls)
	stats := GraphStats{
		Rows:   rows,
		Cols:   cols,
		Walls:  len(walls),
		Traces: traces,
	}
	graphStats[gp] = stats
	return stats
}

func init() {
	graphStats = make(map[*common.Grid]GraphStats)
	OppositeDir = make(map[ConnectionOrder]ConnectionOrder)
	ConnectorTraces = make(map[ConnectionOrder]Traces)
	ConnectorsTrace = make(map[ConnectionOpenState]Trace)

	pConnectorOrder := make(map[common.Pos]ConnectionOrder)

	for t, cos := range TraceConnectors {
		ConnectorsTrace[cos] = t
	}

	for d, p := range common.AdjacentDirs {
		pConnectorOrder[p] = ConnectionOrder(d)
		if _, exists := ConnectorTraces[ConnectionOrder(d)]; !exists {
			ConnectorTraces[ConnectionOrder(d)] = make([]Trace, 0)
		}
		for trace, connectors := range TraceConnectors {
			if connectors[ConnectionOrder(d)] == 1 {
				ConnectorTraces[ConnectionOrder(d)] = append(ConnectorTraces[ConnectionOrder(d)], trace)
			}
		}
	}

	for p, d := range pConnectorOrder {
		OppositeDir[d] = pConnectorOrder[p.OppositeDir()]
	}
}

func main() {
	g := common.ConvertGrid(files.MustGetLines(`../data.txt`))
	gStats := getGraphStats(g)

	eo := make(EmptyOverlay)

	changed := true
	empty := g.Find(Empty)
	initialEmptyCount := len(empty)
	for changed {
		next := make(common.Positions, 0, len(empty))
		for _, ep := range empty {
			traces := possible(open(g, ep, eo))
			if len(traces) == 1 {
				g.Set(ep, byte(traces[0]))
			} else {
				next = append(next, ep)
			}
		}
		if len(next) == len(empty) {
			changed = false
		}
		empty = next
	}

	fmt.Println("graph dimensions:", gStats.Rows, "x", gStats.Cols)
	fmt.Println("initial empty count:", initialEmptyCount, "empty count after initial deduction:", len(empty))
	fmt.Println("graph wall count:", gStats.Walls, "total tiles:", gStats.Rows*gStats.Cols, "total non wall tiles:", gStats.Traces)

	if len(empty) == 0 {
		g.Print()
		fmt.Println(score(g, eo))
		return
	}

	for _, ep := range empty {
		eo[ep] = Empty
	}

	options := getNextEmptyOptions(g, eo)
	fmt.Println("initial empty options:", options)

	cartesianProductSize := big.NewInt(int64(len(options[0].Traces)))
	factor := new(big.Int)
	for _, o := range options[1:] {
		factor.SetInt64(int64(len(o.Traces)))
		cartesianProductSize.Mul(cartesianProductSize, factor)
	}
	f := new(big.Float).SetInt(cartesianProductSize)
	fmt.Println("Cartesian product size:", fmt.Sprintf("%.6e", f))

	//fmt.Println("======")
	//printGrid(g, eo)
	//fmt.Println("======")

	var solve func() bool
	solve = func() bool {
		options := getNextEmptyOptions(g, eo)
		emptyCount := eo.EmptyCount()
		if len(options) == 0 || emptyCount != len(options) {
			return false
		}
		for _, t := range options[0].Traces {
			eo[options[0].Pos] = t
			if connects(g, eo, options[0].Pos) {
				cycleLength := countCycleLength(g, options[0].Pos, eo)
				if cycleLength == gStats.Traces {
					return true
				}
				if cycleLength > 0 {
					eo[options[0].Pos] = Empty
					return false
				}
			}
			if solve() {
				return true
			}
			eo[options[0].Pos] = Empty
		}
		return false
	}

	if solve() {
		for p, t := range eo {
			if t == Empty {
				panic("didn't solve")
			}
			g.Set(p, byte(t))
		}
		g.Print()
		fmt.Println(score(g, eo))
	} else {
		fmt.Println("couldn't solve")
	}

}

func printGrid(g common.Grid, eo EmptyOverlay) {
	og := g.Clone()
	for p, t := range eo {
		og.Set(p, byte(t))
	}
	og.Print()
}

func connects(g common.Grid, eo EmptyOverlay, p common.Pos) bool {
	trace := gVal(g, eo, p)
	for d, b := range TraceConnectors[Trace(trace)] {
		if b == 1 {
			ot := gVal(g, eo, p.Add(common.AdjacentDirs[d]))
			if ot == Wall || ot == Empty {
				return false
			}
			od := OppositeDir[ConnectionOrder(d)]
			if TraceConnectors[Trace(ot)][od] == -1 {
				return false
			}
		}
	}
	return true
}

type EmptyOptions struct {
	Pos    common.Pos
	Traces Traces
}

func getNextEmptyOptions(g common.Grid, eo EmptyOverlay) []EmptyOptions {
	options := deduceEmptyOptions(g, eo)
	slices.SortFunc(options, func(a, b EmptyOptions) int {
		return cmp.Compare(len(a.Traces), len(b.Traces))
	})
	return options
}

func deduceEmptyOptions(g common.Grid, eo EmptyOverlay) []EmptyOptions {
	options := make([]EmptyOptions, 0, len(eo))
	for ep, trace := range eo {
		if trace == Empty {
			traces := possible(open(g, ep, eo))
			if len(traces) > 0 {
				options = append(options, EmptyOptions{Pos: ep, Traces: traces})
			}
		}
	}
	return options
}

func gVal(g common.Grid, eo EmptyOverlay, p common.Pos) byte {
	t := Trace(g.Val(p))
	if t == Empty {
		return byte(eo.Trace(p))
	}
	return byte(t)
}

// possible returns a list of possible traces for a given open state configuration
func possible(cos ConnectionOpenState) Traces {
	if t, exists := ConnectorsTrace[cos]; exists {
		return Traces{t}
	}

	var traces Traces
	for t, tcos := range TraceConnectors {
		if compatible(cos, tcos) {
			traces = append(traces, t)
		}
	}
	//slices.Sort(traces) // deterministic order
	return traces
}

func compatible(cos, tcos ConnectionOpenState) bool {
	for i := range 4 {
		switch cos[i] {
		case 1:
			if tcos[i] != 1 {
				return false
			}
		case -1:
			if tcos[i] != -1 {
				return false
			}
		}
	}
	return true
}

// open returns possible open connectors for a grid pos [DU,DR,DD,DL]
func open(g common.Grid, p common.Pos, eo EmptyOverlay) ConnectionOpenState {
	opened := ConnectionOpenState{-1, -1, -1, -1}
	adjacentTraceOpenedIndexes := make([]ConnectionOrder, 0, 4)

	if g.Contains(p.X, p.Y) {
		if gVal(g, eo, p) != Wall {
			if gVal(g, eo, p) != Empty {
				return TraceConnectors[Trace(gVal(g, eo, p))]
			}
			for d, adjacentDir := range common.AdjacentDirs {
				adjacent := p.Add(adjacentDir)
				if g.Contains(adjacent.X, adjacent.Y) {
					if gVal(g, eo, adjacent) == Empty {
						opened[ConnectionOrder(d)] = 0
					} else if gVal(g, eo, adjacent) != Wall {
						od := OppositeDir[ConnectionOrder(d)]
						if adjacentConnectors, exists := TraceConnectors[Trace(gVal(g, eo, adjacent))]; exists {
							if adjacentConnectors[od] == 1 {
								opened[ConnectionOrder(d)] = 1
								adjacentTraceOpenedIndexes = append(adjacentTraceOpenedIndexes, ConnectionOrder(d))
							}
						}
					}
				}
			}
		}
	}
	if len(adjacentTraceOpenedIndexes) > 2 {
		return ConnectionOpenState{-1, -1, -1, -1}
	} else if len(adjacentTraceOpenedIndexes) == 2 {
		opened = ConnectionOpenState{-1, -1, -1, -1}
		for _, d := range adjacentTraceOpenedIndexes {
			opened[d] = 1
		}
	} else if len(adjacentTraceOpenedIndexes) == 1 {
		gStats := getGraphStats(g)
		e, l, ok := end(g, eo, p, adjacentTraceOpenedIndexes[0])
		if ok && l != gStats.Traces {
			for d, adjacentDir := range common.AdjacentDirs {
				if opened[ConnectionOrder(d)] == 0 && p.Add(adjacentDir) == e {
					opened[ConnectionOrder(d)] = -1
				}
			}
		}
	}
	return opened
}

func end(g common.Grid, eo EmptyOverlay, p common.Pos, dir ConnectionOrder) (common.Pos, int, bool) {
	cur := p.Add(common.AdjacentDirs[dir])
	l := 1
	for {
		connectors, isTrace := TraceConnectors[Trace(gVal(g, eo, cur))]
		if !isTrace || connectors[OppositeDir[dir]] != 1 {
			return common.Pos{}, 0, false
		}
		l++
		for d, b := range connectors {
			if b == 1 && ConnectionOrder(d) != OppositeDir[dir] {
				dir = ConnectionOrder(d)
				break
			}
		}
		cur = cur.Add(common.AdjacentDirs[dir])
		if !g.Contains(cur.X, cur.Y) || cur == p {
			return common.Pos{}, 0, false
		}
		if gVal(g, eo, cur) == Empty {
			return cur, l + 1, true
		}
	}
}

// countCycleLength returns -1 on dead end that is broken, -2 if directed off graph, 0 on not complete (hit an empty), > 0 if there is a cycle length
func countCycleLength(g common.Grid, p common.Pos, eo EmptyOverlay) int {
	//fmt.Println("P:", p)
	if connectors, exists := TraceConnectors[Trace(gVal(g, eo, p))]; exists {
	dirLoop:
		for d, b := range connectors {
			if b == 1 {
				dirIndex := d
				count := 0
				next := p.Add(common.AdjacentDirs[dirIndex])
				for next != p {
					//fmt.Println(next)
					if !g.Contains(next.X, next.Y) {
						panic("we shouldn't have been able to cycle off the grid")
					}
					count++
					t := Trace(gVal(g, eo, next))
					if nextConnectors, nextExists := TraceConnectors[t]; nextExists {
						prevDirIndex, nextDirIndex := -1, -1
						for nd, nb := range nextConnectors {
							if nb == 1 {
								if ConnectionOrder(dirIndex) == OppositeDir[ConnectionOrder(nd)] {
									prevDirIndex = nd
								} else {
									nextDirIndex = nd
								}
							}
						}
						if prevDirIndex == -1 {
							panic("we shouldn't have been able to cycle into a closed trace")
						}
						if nextDirIndex == -1 {
							panic("this should never happen")
						}
						dirIndex = nextDirIndex
						next = next.Add(common.AdjacentDirs[dirIndex])
					} else {
						if t == Wall {
							panic("this should never happen")
						}
						continue dirLoop // this is empty, there wasn't a cycle
					}
				}
				count++
				return count
			}
		}
	}
	return 0
}

// score the grid
func score(g common.Grid, eo EmptyOverlay) int {
	rows, cols := g.Dimensions()
	s := 0
	for r := range rows {
		for c := range cols {
			s += (1 + r + c*1000) * MS[Trace(gVal(g, eo, common.Pos{Y: r, X: c}))]
		}
	}
	return s
}

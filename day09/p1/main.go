package main

import (
	"fmt"
	"slices"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/collection"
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

type ConnectionOpenState [4]bool
type Trace byte
type Traces []Trace

func (ts Traces) Has(t Trace) bool {
	return slices.Contains(ts, t)
}

var (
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
		UL: {false, true, true, false},
		UR: {false, false, true, true},
		LL: {true, true, false, false},
		LR: {true, false, false, true},
		V:  {true, false, true, false},
		H:  {false, true, false, true},
	}

	// ConnectorsTrace maps our ConnectionOpenState arrays back to the Trace
	ConnectorsTrace map[ConnectionOpenState]Trace

	// ConnectorTraces maps our connection directions
	// e.g. if we want a trace for DU (up) that should be V, LL, LR
	ConnectorTraces map[ConnectionOrder]Traces

	// OppositeDir maps our ConnectionOrder direction number, to the opposite ConnectionOrder
	// e.g. DU should be DD
	OppositeDir map[ConnectionOrder]ConnectionOrder
)

func init() {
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
			if connectors[ConnectionOrder(d)] {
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

	changed := true
	empty := getEmpty(g)
	for changed {
		next := make(common.Positions, 0, len(empty))
		for _, ep := range empty {
			traces := possible(open(g, ep))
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

	g.Print()
	fmt.Println(score(g))
}

func getEmpty(g common.Grid) common.Positions {
	return g.Find(Empty)
}

// possible returns a list of possible traces for a given open state configuration
func possible(cos ConnectionOpenState) Traces {
	if t, exists := ConnectorsTrace[cos]; exists {
		return Traces{t}
	}
	traces := make(map[Trace]bool)
	for t, tcos := range TraceConnectors {
		count := 0
		for i := range tcos {
			if tcos[i] && cos[i] {
				count++
			}
		}
		if count == 2 {
			traces[t] = true
		}
	}
	return collection.MapKeys(traces)
}

// open returns possible open connectors for a grid pos [DU,DR,DD,DL]
func open(g common.Grid, p common.Pos) ConnectionOpenState {
	var opened ConnectionOpenState
	adjacentTraceOpenedIndexes := make([]ConnectionOrder, 0, 4)
	if g.Contains(p.X, p.Y) {
		if g.Val(p) != Wall {
			if g.Val(p) != Empty {
				return TraceConnectors[Trace(g.Val(p))]
			}
			for d, adjacentDir := range common.AdjacentDirs {
				adjacent := p.Add(adjacentDir)
				if g.Contains(adjacent.X, adjacent.Y) {
					if g.Val(adjacent) == Empty {
						opened[ConnectionOrder(d)] = true
					} else if g.Val(adjacent) != Wall {
						od := OppositeDir[ConnectionOrder(d)]
						if adjacentConnectors, exists := TraceConnectors[Trace(g.Val(adjacent))]; exists {
							if adjacentConnectors[od] {
								opened[ConnectionOrder(d)] = true
								adjacentTraceOpenedIndexes = append(adjacentTraceOpenedIndexes, ConnectionOrder(d))
							}
						}
					}
				}
			}
		}
	}
	if len(adjacentTraceOpenedIndexes) == 2 {
		opened = ConnectionOpenState{false, false, false, false}
		for _, d := range adjacentTraceOpenedIndexes {
			opened[d] = true
		}
	} else if len(adjacentTraceOpenedIndexes) > 2 {
		return ConnectionOpenState{false, false, false, false}
	}
	return opened
}

// score the grid
func score(g common.Grid) int {
	rows, cols := g.Dimensions()
	s := 0
	for r := range rows {
		for c := range cols {
			s += (1 + r + c*1000) * MS[Trace(g[r][c])]
		}
	}
	return s
}

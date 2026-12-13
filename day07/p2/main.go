package main

import (
	"fmt"
	"math"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
	"github.com/mbordner/aoc2026/common/matrices"
)

var (
	reBetween    = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	reLocation   = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	reOffset     = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	reLocationID = regexp.MustCompile(`(\w+)\s+.*`)
)

type Between struct {
	ID0 string
	ID1 string
	ID2 string
}

type Displacement struct {
	Displacement common.Pos
	ID           string
}

type Location struct {
	ID            string
	Displacements []*Displacement
	Betweens      []*Between
	Pos           *common.Pos
}

func (l *Location) GetPos(locations Locations) *common.Pos {
	return l.getPos(locations, make(map[string]bool))
}

func (l *Location) getPos(locations Locations, visited map[string]bool) *common.Pos {
	if l.Pos != nil {
		return l.Pos
	}
	if visited[l.ID] {
		return nil
	}

	visited[l.ID] = true

	for _, d := range l.Displacements {
		l2 := locations.GetLocation(d.ID)
		if l2 == nil {
			continue
		}
		p2 := l2.getPos(locations, visited)
		if p2 == nil {
			continue
		}
		p := p2.Add(d.Displacement)
		l.Pos = &p
		return l.Pos
	}

	for _, b := range l.Betweens {
		pos := 1
		if l.ID == b.ID0 {
			pos = 0
		} else if l.ID == b.ID2 {
			pos = 2
		}

		if pos == 1 {
			l0 := locations.GetLocation(b.ID0)
			l2 := locations.GetLocation(b.ID2)
			if l0 == nil || l2 == nil {
				continue
			}
			p0, p2 := l0.getPos(locations, visited), l2.getPos(locations, visited)
			if p0 == nil || p2 == nil {
				continue
			}

			dx := p2.X - p0.X
			dy := p2.Y - p0.Y
			p := p0.Add(common.Pos{X: dx / 2, Y: dy / 2})
			l.Pos = &p
			return l.Pos

		} else if pos == 0 {
			l1 := locations.GetLocation(b.ID1)
			l2 := locations.GetLocation(b.ID2)
			if l1 == nil || l2 == nil {
				continue
			}
			p1, p2 := l1.getPos(locations, visited), l2.getPos(locations, visited)
			if p1 == nil || p2 == nil {
				continue
			}

			p := p1.Sub(p2.Sub(*p1))
			l.Pos = &p
			return l.Pos

		}

		// else pos == 2
		l0 := locations.GetLocation(b.ID0)
		l1 := locations.GetLocation(b.ID1)
		if l0 == nil || l1 == nil {
			continue
		}
		p0, p1 := l0.getPos(locations, visited), l1.getPos(locations, visited)
		if p0 == nil || p1 == nil {
			continue
		}

		p := p1.Add(p1.Sub(*p0))
		l.Pos = &p
		return l.Pos
	}

	delete(visited, l.ID)
	return nil
}

type Locations map[string]*Location

func (l Locations) GetLocation(id string) *Location {
	if loc, ok := l[id]; ok {
		return loc
	}
	return nil
}

func main() {
	locations := getLocations("../data.txt")
	shovel := locations.GetLocation("SHOVEL").GetPos(locations)
	fmt.Println(shovel)

	printStats := func() {
		count := 0
		for _, loc := range locations {
			if loc.Pos != nil {
				count++
			}
		}

		fmt.Println("len locations:", len(locations), "known count:", count)
	}

	queue := make(common.Queue[string], 0, 1000)

	for id, loc := range locations {
		if loc.Pos != nil {
			queue.Enqueue(id)
		}
	}

	printStats()

	fmt.Println("attempting to increase known count by expanding out from known locations with bfs")

	for !queue.Empty() {
		id := *(queue.Dequeue())
		loc := locations.GetLocation(id)
		p := *(loc.Pos)
		for _, d := range loc.Displacements {
			id2 := d.ID
			l2 := locations.GetLocation(id2)
			if l2.Pos == nil {
				p2 := p.Sub(d.Displacement)
				l2.Pos = &p2
				queue.Enqueue(id2)
			}
		}
		for _, b := range loc.Betweens {
			pos := 1
			if id == b.ID0 {
				pos = 0
			} else if id == b.ID2 {
				pos = 2
			}
			if pos == 1 {
				l0 := locations.GetLocation(b.ID0)
				p0 := l0.Pos
				l2 := locations.GetLocation(b.ID2)
				p2 := l2.Pos
				if p0 == nil && p2 != nil {
					t := p.Sub(p2.Sub(p))
					l0.Pos = &t
					queue.Enqueue(l0.ID)
				}
				if p2 == nil && p0 != nil {
					t := p.Add(p.Sub(*p0))
					l2.Pos = &t
					queue.Enqueue(l2.ID)
				}
			} else if pos == 0 {
				l1 := locations.GetLocation(b.ID1)
				p1 := l1.Pos
				l2 := locations.GetLocation(b.ID2)
				p2 := l2.Pos
				if p1 == nil && p2 != nil {
					dx := p2.X - p.X
					dy := p2.Y - p.Y
					t := p.Add(common.Pos{X: dx / 2, Y: dy / 2})
					l1.Pos = &t
					queue.Enqueue(l1.ID)
				}
				if p2 == nil && p1 != nil {
					t := p1.Add(p1.Sub(p))
					l2.Pos = &t
					queue.Enqueue(l2.ID)
				}
			} else if pos == 2 {
				l0 := locations.GetLocation(b.ID0)
				p0 := l0.Pos
				l1 := locations.GetLocation(b.ID1)
				p1 := l1.Pos
				if p0 == nil && p1 != nil {
					t := p1.Sub(p.Sub(*p1))
					l0.Pos = &t
					queue.Enqueue(l0.ID)
				}
				if p1 == nil && p0 != nil {
					dx := p.X - p0.X
					dy := p.Y - p0.Y
					t := p0.Add(common.Pos{X: dx / 2, Y: dy / 2})
					l1.Pos = &t
					queue.Enqueue(l1.ID)
				}
			}
		}
	}

	printStats()

	fmt.Println("solving remaining with RREF")
	solveRemaining(locations)

	printStats()

	x := locations.GetLocation("X").GetPos(locations)
	fmt.Println(x)

}

func solveRemaining(locations Locations) {
	// assign column indices 0..n-1 to unknown locations
	ids := make(map[string]int)
	var unknowns []string
	for id, loc := range locations {
		if loc.Pos == nil {
			ids[id] = len(unknowns)
			unknowns = append(unknowns, id)
		}
	}
	n := len(unknowns)
	if n == 0 {
		return
	}

	var matX, matY [][]float64
	addRow := func(terms map[string]float64, rhsX, rhsY float64) {
		rowX := make([]float64, n+1)
		rowY := make([]float64, n+1)
		hasUnknown := false
		for id, coeff := range terms {
			loc := locations.GetLocation(id)
			if loc.Pos != nil {
				rhsX -= coeff * float64(loc.Pos.X)
				rhsY -= coeff * float64(loc.Pos.Y)
			} else {
				rowX[ids[id]] += coeff
				rowY[ids[id]] += coeff
				hasUnknown = true
			}
		}
		if hasUnknown {
			rowX[n] = rhsX
			rowY[n] = rhsY
			matX = append(matX, rowX)
			matY = append(matY, rowY)
		}
	}

	// add equations for displacements (loc - d.ID = d.Displacement)
	//   A is +dx,+dy from B
	//   A - B = d -> (+1)A + (-1)B = d
	// and betweens (2*ID1 - ID0 - ID2 = 0)
	//   ID1 is between ID0 and ID2
	//   (ID2-ID0)/2 + ID0  = ID1  -> (+2)ID1 = (+1)ID2 + (-1)ID0 + (+2)ID0  -> (+2)ID1 = (+1)ID2 + (+1)ID0 -> (+2)ID1 + (-1)ID0 + (-1)ID2 = 0

	seenBetween := make(map[*Between]bool)
	for id, loc := range locations {
		for _, d := range loc.Displacements {
			addRow(
				map[string]float64{id: 1, d.ID: -1},
				float64(d.Displacement.X),
				float64(d.Displacement.Y),
			)
		}
		for _, b := range loc.Betweens {
			if seenBetween[b] {
				continue
			}
			seenBetween[b] = true
			addRow(
				map[string]float64{b.ID1: 2, b.ID0: -1, b.ID2: -1},
				0,
				0,
			)
		}
	}

	// solve with RREF and populate positions
	rrefX := matrices.ToFloatReducedEchelonForm(matX)
	rrefY := matrices.ToFloatReducedEchelonForm(matY)

	valsX := make([]int, n)
	for _, row := range rrefX {
		for c := range n {
			if math.Abs(row[c]-1) < matrices.Epsilon {
				valsX[c] = int(math.Round(row[n]))
				break
			}
		}
	}
	valsY := make([]int, n)
	for _, row := range rrefY {
		for c := range n {
			if math.Abs(row[c]-1) < matrices.Epsilon {
				valsY[c] = int(math.Round(row[n]))
				break
			}
		}
	}

	for c, id := range unknowns {
		p := common.Pos{X: valsX[c], Y: valsY[c]}
		locations.GetLocation(id).Pos = &p
	}
}

func getLocations(filename string) Locations {
	locations := make(Locations)

	initLoc := func(id string) *Location {
		if _, exists := locations[id]; !exists {
			locations[id] = &Location{ID: id}
			locations[id].Betweens = make([]*Between, 0)
			locations[id].Displacements = make([]*Displacement, 0)
		}
		return locations[id]
	}

	getLoc := func(id string) *Location {
		loc := locations.GetLocation(id)
		if loc == nil {
			loc = initLoc(id)
		}
		return loc
	}

	for line := range files.MustGetLinesSeq(filename) {
		if reLocationID.MatchString(line) {
			matches := reLocationID.FindStringSubmatch(line)
			loc := initLoc(matches[1])
			if reLocation.MatchString(line) {
				matches = reLocation.FindStringSubmatch(line)
				x := common.IntVal[int](matches[2])
				y := common.IntVal[int](matches[3])
				p := common.Pos{X: x, Y: y}
				loc.Pos = &p
			} else if reBetween.MatchString(line) {
				matches = reBetween.FindStringSubmatch(line)
				between := &Between{ID0: matches[2], ID1: loc.ID, ID2: matches[3]}
				loc.Betweens = append(loc.Betweens, between)
				loc0 := getLoc(matches[2])
				loc0.Betweens = append(loc0.Betweens, between)
				loc2 := getLoc(matches[3])
				loc2.Betweens = append(loc2.Betweens, between)
			} else if reOffset.MatchString(line) {
				matches = reOffset.FindStringSubmatch(line)
				xOffset := common.IntVal[int](matches[2][1:])
				if matches[2][0] == '-' {
					xOffset = -xOffset
				}
				yOffset := common.IntVal[int](matches[3][1:])
				if matches[3][0] == '-' {
					yOffset = -yOffset
				}
				d := &Displacement{ID: matches[4], Displacement: common.Pos{X: xOffset, Y: yOffset}}
				loc.Displacements = append(loc.Displacements, d)
				loc2 := getLoc(matches[4])
				loc2.Displacements = append(loc2.Displacements, &Displacement{ID: loc.ID, Displacement: common.Pos{X: -d.Displacement.X, Y: -d.Displacement.Y}})

			}
		}
	}
	return locations
}

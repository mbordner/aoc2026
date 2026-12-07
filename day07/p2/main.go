package main

import (
	"fmt"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

var (
	reBetween    = regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	reLocation   = regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	reOffset     = regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	reLocationID = regexp.MustCompile(`(\w+)\s+.*`)
)

type Between struct {
	ID1 string
	ID2 string
}

type Displacement struct {
	Displacement common.Pos
	ID2          string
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

	for _, b := range l.Betweens {
		l1 := locations.GetLocation(b.ID1)
		l2 := locations.GetLocation(b.ID2)
		if l1 == nil || l2 == nil {
			continue
		}
		l1p := l1.getPos(locations, visited)
		l2p := l2.getPos(locations, visited)
		if l1p == nil || l2p == nil {
			continue
		}
		dx := l2p.X - l1p.X
		dy := l2p.Y - l1p.Y
		p := l1p.Add(common.Pos{X: dx / 2, Y: dy / 2})
		l.Pos = &p
		return l.Pos
	}

	for _, d := range l.Displacements {
		l2 := locations.GetLocation(d.ID2)
		if l2 == nil {
			continue
		}
		l2p := l2.getPos(locations, visited)
		if l2p == nil {
			continue
		}
		p := l2p.Sub(d.Displacement)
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

	x := locations.GetLocation("X").GetPos(locations)
	fmt.Println(x)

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
				between := &Between{ID1: matches[2], ID2: matches[3]}
				loc.Betweens = append(loc.Betweens, between)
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
				loc.Displacements = append(loc.Displacements, &Displacement{ID2: matches[4], Displacement: common.Pos{X: xOffset, Y: yOffset}})
			}
		}
	}
	for id, location := range locations {
		for _, d := range location.Displacements {
			id1 := d.ID2
			loc := initLoc(id1)
			loc.Displacements = append(loc.Displacements, &Displacement{ID2: id, Displacement: common.Pos{X: -d.Displacement.X, Y: -d.Displacement.Y}})
		}
	}
	return locations
}

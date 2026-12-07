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

type Location struct {
	ID         string
	Directions string
	Pos        *common.Pos
}

func (l *Location) GetPos(locations Locations) *common.Pos {
	if l.Pos != nil {
		return l.Pos
	}
	directions := l.Directions
	if reLocation.MatchString(directions) {
		matches := reLocation.FindStringSubmatch(directions)
		x := common.IntVal[int](matches[2])
		y := common.IntVal[int](matches[3])
		p := common.Pos{X: x, Y: y}
		l.Pos = &p
	} else if reBetween.MatchString(directions) {
		matches := reBetween.FindStringSubmatch(directions)
		l1ID := matches[2]
		l2ID := matches[3]
		l1 := locations.GetLocation(l1ID)
		l2 := locations.GetLocation(l2ID)
		if l1 == nil || l2 == nil {
			panic("invalid location")
		}
		l1p := l1.GetPos(locations)
		l2p := l2.GetPos(locations)
		dx := l2p.X - l1p.X
		dy := l2p.Y - l1p.Y
		x := dx/2 + l1p.X
		y := dy/2 + l1p.Y
		p := common.Pos{X: x, Y: y}
		l.Pos = &p
	} else if reOffset.MatchString(directions) {
		matches := reOffset.FindStringSubmatch(directions)
		xOffset := common.IntVal[int](matches[2][1:])
		if matches[2][0] == '-' {
			xOffset = -xOffset
		}
		yOffset := common.IntVal[int](matches[3][1:])
		if matches[3][0] == '-' {
			yOffset = -yOffset
		}
		l2 := locations.GetLocation(matches[4])
		if l2 == nil {
			panic("invalid location")
		}
		l2p := l2.GetPos(locations)
		p := l2p.Add(common.Pos{X: xOffset, Y: yOffset})
		l.Pos = &p
	}
	return l.Pos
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
	fmt.Println(locations.GetLocation("SHOVEL").GetPos(locations))
}

func getLocations(filename string) Locations {
	locations := make(Locations)
	for line := range files.MustGetLinesSeq(filename) {
		if reLocationID.MatchString(line) {
			matches := reLocationID.FindStringSubmatch(line)
			locations[matches[1]] = &Location{ID: matches[1], Directions: line}
		}
	}
	return locations
}

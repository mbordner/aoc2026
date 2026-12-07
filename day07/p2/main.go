package main

import (
	"fmt"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/collection"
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
	Directions []string
	Pos        *common.Pos
}

func (l *Location) GetPos(locations Locations) *common.Pos {
	if l.Pos != nil {
		return l.Pos
	}
	for _, directions := range l.Directions {
		if reLocation.MatchString(directions) {
			matches := reLocation.FindStringSubmatch(directions)
			x := common.IntVal[int](matches[2])
			y := common.IntVal[int](matches[3])
			p := common.Pos{X: x, Y: y}
			l.Pos = &p
			break
		} else if reBetween.MatchString(directions) {
			matches := reBetween.FindStringSubmatch(directions)
			l1ID := matches[2]
			l2ID := matches[3]
			l1 := locations.GetLocation(l1ID)
			l2 := locations.GetLocation(l2ID)
			if l1 == nil || l2 == nil {
				continue
			}
			l1p := l1.GetPos(locations)
			l2p := l2.GetPos(locations)
			if l1p == nil || l2p == nil {
				continue
			}
			dx := l2p.X - l1p.X
			dy := l2p.Y - l1p.Y
			x := dx/2 + l1p.X
			y := dy/2 + l1p.Y
			p := common.Pos{X: x, Y: y}
			l.Pos = &p
			break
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
				continue
			}
			l2p := l2.GetPos(locations)
			if l2p == nil {
				continue
			}
			p := l2p.Add(common.Pos{X: xOffset, Y: yOffset})
			l.Pos = &p
			break
		}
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
	shovel := locations.GetLocation("SHOVEL").GetPos(locations)
	fmt.Println(shovel)

	fmt.Println(len(locations))
	positions := make(common.PosContainer)
	mapper := make(common.PosMapper[*Location])
	for _, location := range locations {
		p := location.GetPos(locations)
		if p != nil {
			positions[*p] = true
			mapper[*p] = location
		}
	}

	fmt.Println(len(positions))

	for _, location := range collection.MapValues(mapper) {
		fmt.Println(location.ID)
	}

}

func getLocations(filename string) Locations {
	locations := make(Locations)
	for line := range files.MustGetLinesSeq(filename) {
		if reLocationID.MatchString(line) {
			matches := reLocationID.FindStringSubmatch(line)
			if _, exists := locations[matches[1]]; !exists {
				locations[matches[1]] = &Location{ID: matches[1]}
				locations[matches[1]].Directions = make([]string, 0)
			}
			locations[matches[1]].Directions = append(locations[matches[1]].Directions, line)
		}
	}
	return locations
}

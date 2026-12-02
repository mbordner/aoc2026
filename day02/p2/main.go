package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common/files"
)

var (
	waypoints = []byte(`roygbv`)
)

func main() {
	fmt.Println(distance(rearrange(files.MustGetContent(`../data.txt`))))
}

// we always start on r, and if we're seeking the max distance arrangement, it is just
// collecting all available waypoints in the instructions in reverse from r
// once we find a waypoint in the instruction set, we know it will yield the
// greatest distance (6) if that waypoint repeats, so i'm just calculating
// what i already know will give the greatest distance up front instead of
// looping through each step and figuring out what would be the furthest distance
// from each step with what is left
func rearrange(instructions []byte) []byte {
	counts := make(map[byte]int)
	for _, instruction := range instructions {
		if _, exists := counts[instruction]; !exists {
			counts[instruction] = 0
		}
		counts[instruction]++
	}
	arrangement := make([]byte, len(instructions))
	i := 0
	prev := before('r')
	for p := len(prev) - 1; p >= 0; p-- {
		if count, exists := counts[prev[p]]; exists {
			for c := count; c > 0; c-- {
				arrangement[i] = prev[p]
				i++
			}
		}
	}
	return arrangement
}

func before(color byte) []byte {
	for p := 0; p < len(waypoints); p++ {
		if waypoints[p] == color {
			b := make([]byte, len(waypoints))
			copy(b, waypoints[p+1:])
			copy(b[len(waypoints[p+1:]):], waypoints[0:p+1])
			return b
		}
	}
	return waypoints
}

func distance(instructions []byte) int {
	d := 0
	ptr := 0

	for _, instruction := range instructions {
		if instruction == waypoints[ptr] {
			d += len(waypoints)
		} else {
			for waypoints[ptr] != instruction {
				ptr++
				if ptr >= len(waypoints) {
					ptr = 0
				}
				d++
			}
		}
	}
	return d
}

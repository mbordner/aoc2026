package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common/files"
)

var (
	waypoints = []byte(`roygbv`)
)

func main() {
	instructions := files.MustGetContent(`../data.txt`)
	fmt.Println(distance(instructions))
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

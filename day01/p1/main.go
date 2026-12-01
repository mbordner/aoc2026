package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common/array/ints"
	"github.com/mbordner/aoc2026/common/counts"
	"github.com/mbordner/aoc2026/common/files"
)

func main() {

	ids := ints.NumVals(string(files.MustGetContent("../data.txt")))

	idCounts := make(counts.Counts[int64])

	for _, id := range ids {
		idCounts.Add(id)
	}

	values := idCounts.ValuesDescending()

	val := values[0].Value
	for _, count := range values[1:3] {
		val *= count.Value
	}

	fmt.Println(val)
}

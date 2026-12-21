package main

import (
	"fmt"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/array"
	"github.com/mbordner/aoc2026/common/array/ints"
	"github.com/mbordner/aoc2026/common/counts"
	"github.com/mbordner/aoc2026/common/files"
)

func main() {

	idCounts := make(counts.Counts[int64])

	for id := range ints.NumValsSeq(files.MustGetLinesSeq("../data.txt")) {
		idCounts.Add(id)
	}

	values := common.MapSlice(idCounts.ValuesDescending()[0:3], func(_ int, v counts.ValueCount[int64]) int64 {
		return v.Value
	})

	fmt.Println(array.ProductNumbers[int64](values))

}

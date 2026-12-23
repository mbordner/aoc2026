package main

import (
	"fmt"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

var (
	reAcc = regexp.MustCompile(`acc\s+=\s+(-?\d+|acc)\s(\+|\-)\s+(-?\d+|acc)(?:\s+if\s+acc\s+(>|<)\s+(-?\d+))*`)
)

func main() {
	acc := int64(2026)
	for line := range files.MustGetLinesSeq("../data.txt") {
		matches := reAcc.FindStringSubmatch(line)
		condition := true
		if matches[4] != "" {
			c := common.IntVal[int64](matches[5])
			switch matches[4] {
			case ">":
				if acc <= c {
					condition = false
				}
			case "<":
				if acc >= c {
					condition = false
				}
			}
		}
		if condition {
			if matches[2] == "-" {
				n := common.IntVal[int64](matches[1])
				acc = n - acc
			} else {
				n := common.IntVal[int64](matches[3])
				acc = acc + n
			}
		}
	}
	fmt.Println(acc)
}

package main

import (
	"fmt"
	"math/big"
	"regexp"

	"github.com/mbordner/aoc2026/common/files"
)

var (
	reAcc = regexp.MustCompile(`acc\s+=\s+(-?\d+|acc)\s(\+|\-)\s+(-?\d+|acc)(?:\s+if\s+acc\s+(>|<)\s+(-?\d+))*`)
)

func main() {
	acc := big.NewInt(2026)
	for line := range files.MustGetLinesSeq("../data.txt") {
		matches := reAcc.FindStringSubmatch(line)
		condition := true
		if matches[4] != "" {
			c, _ := new(big.Int).SetString(matches[5], 10)
			switch matches[4] {
			case ">":
				if acc.Cmp(c) <= 0 {
					condition = false
				}
			case "<":
				if acc.Cmp(c) >= 0 {
					condition = false
				}
			}
		}
		if condition {
			if matches[2] == "-" {
				n, _ := new(big.Int).SetString(matches[1], 10)
				acc = acc.Sub(n, acc)
			} else {
				n, _ := new(big.Int).SetString(matches[3], 10)
				acc = acc.Add(acc, n)
			}
		}
	}
	fmt.Println(acc)
}

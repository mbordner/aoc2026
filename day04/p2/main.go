package main

import (
	"fmt"
	"strings"

	"github.com/mbordner/aoc2026/common/files"
)

var (
	letters = []byte(`roygbv`)
)

const (
	wild  = '?'
	empty = byte(0)
)

func main() {
	lines := files.MustGetLines("../data.txt")
	fmt.Println(minSeqLen([]byte(strings.Join(lines, ""))))
}

func minSeqLen(pattern []byte) int {
slotsLoop:
	for slots := 1; slots <= len(pattern); slots++ {
		seq := make([]byte, slots)

		for i, b := range pattern {
			if b == wild {
				continue
			}
			slot := i % slots
			if seq[slot] == empty {
				seq[slot] = b
			} else if seq[slot] != b {
				// we have a collision, and this slot is already used
				continue slotsLoop
			}
		}

		for i := range seq {
			if seq[i] == empty {
				seq[i] = letters[0]
			}
		}

		if matches(seq, pattern) {
			return slots
		}
	}
	return len(pattern)
}

func matches(seq []byte, pattern []byte) bool {
	s, p := 0, 0
	sl, pl := len(seq), len(pattern)

	for {
		if pattern[p] != wild {
			if seq[s] != pattern[p] {
				return false
			}
		}
		s++
		if s == sl {
			s = 0
		}
		p++
		if p == pl {
			break
		}
	}

	return true
}

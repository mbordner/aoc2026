package main

import (
	"fmt"
	"math"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
	"github.com/mbordner/aoc2026/common/ranges"
)

type inst struct {
	op      string // "+" or "-"
	val     int64
	condOp  string // "", "<", ">"
	condVal int64
}

var reAcc = regexp.MustCompile(`^acc\s+=\s+(-?\d+|acc)\s+(\+|-)\s+(-?\d+|acc)(?:\s+if\s+acc\s+(>|<)\s+(-?\d+))?$`)

func parseInstructions(lines []string) []inst {
	prog := make([]inst, 0, len(lines))
	for _, line := range lines {
		m := reAcc.FindStringSubmatch(line)
		if m == nil {
			panic("unmatched line: " + line)
		}
		op := m[2]
		rawVal := m[3]
		if op == "-" {
			rawVal = m[1]
		}
		val := common.IntVal[int64](rawVal)
		var condVal int64
		if m[4] != "" {
			condVal = common.IntVal[int64](m[5])
		}
		prog = append(prog, inst{op: op, val: val, condOp: m[4], condVal: condVal})
	}
	return prog
}

func newCollection(l, r int64) *ranges.Collection[int64] {
	c := new(ranges.Collection[int64])
	if l <= r {
		_, _ = c.Add(l, r)
	}
	return c
}

// condCollection returns the set of values satisfying `acc < condVal` or `acc > condVal`.
func condCollection(condOp string, condVal int64) (*ranges.Collection[int64], bool) {
	switch condOp {
	case "<":
		return newCollection(math.MinInt64, condVal-1), true
	case ">":
		return newCollection(condVal+1, math.MaxInt64), true
	default:
		return nil, false
	}
}

func prevCollection(after *ranges.Collection[int64], in inst) *ranges.Collection[int64] {
	out := new(ranges.Collection[int64])
	pairs := after.ValuePairs()

	// 1. executed path: invert op on each [l, r] pair, then clip to cond (if any).
	mapped := new(ranges.Collection[int64])
	for i := 0; i < len(pairs); i += 2 {
		l, r := pairs[i], pairs[i+1]
		var invL, invR int64
		if in.op == "+" {
			invL, invR = l-in.val, r-in.val
		} else {
			invL, invR = in.val-r, in.val-l
		}
		_, _ = mapped.Add(invL, invR)
	}
	if cond, hasCond := condCollection(in.condOp, in.condVal); hasCond {
		mapped = mapped.Intersect(cond)
	}
	out = out.AddCollection(mapped)

	// 2. skipped path: `after` itself, only for values that fail cond.
	if cond, hasCond := condCollection(in.condOp, in.condVal); hasCond {
		skipped := after.SubtractCollection(cond)
		out = out.AddCollection(skipped)
	}

	return out
}

func stepForward(acc int64, in inst) int64 {
	match := in.condOp == "" ||
		(in.condOp == "<" && acc < in.condVal) ||
		(in.condOp == ">" && acc > in.condVal)
	if !match {
		return acc
	}
	if in.op == "+" {
		return acc + in.val
	}
	return in.val - acc
}

func runForward(prog []inst, start int64) int64 {
	acc := start
	for _, in := range prog {
		acc = stepForward(acc, in)
	}
	return acc
}

func main() {
	var rawLines []string
	for line := range files.MustGetLinesSeq("../data.txt") {
		rawLines = append(rawLines, line)
	}
	lines := common.Filter(rawLines, "")
	prog := parseInstructions(lines)

	const target int64 = 2026
	states := newCollection(target, target)
	for i := len(prog) - 1; i >= 0; i-- {
		states = prevCollection(states, prog[i])
	}

	pairs := states.ValuePairs()
	fmt.Printf("ranges: %d, total starting values: %d\n", len(pairs)/2, states.Len())

	// forward verification check on endpoints and midpoints of each range.
	mismatches := 0
	for i := 0; i < len(pairs); i += 2 {
		l, r := pairs[i], pairs[i+1]
		samples := []int64{l, r, l + (r-l)/2}
		for _, x := range samples {
			if got := runForward(prog, x); got != target {
				mismatches++
				fmt.Printf("MISMATCH: start=%d got=%d want=%d\n", x, got, target)
			}
		}
	}
	fmt.Printf("forward verification mismatches: %d\n", mismatches)
}

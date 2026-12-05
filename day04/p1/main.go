package main

import (
	"fmt"
	"iter"
	"math"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

var (
	letters = []byte(`roygbv`)
)

const (
	wild = '?'
)

// too high 8826
// 8136
// 7935 too high

// 7917 not right
func main() {
	count := 0
	for line := range files.MustGetLinesSeq("../data.txt") {
		pattern := []byte(line)
		for _, seq := range sequences(getLetters(pattern), pattern) {
			check := make([]byte, len(seq))
			copy(check, seq)
			if matches(check, pattern) {
				count += len(check)
				break
			}
		}
	}
	fmt.Println(count)
}

func maxSidId(letters []byte, wilds int) int {
	sid := 0
	for w := 1; w <= wilds; w++ {
		sid += int(math.Pow(float64(len(letters)), float64(w)))
	}
	return sid
}

func sidRangeForLen(base, length int) (int, int) {
	start, pow := 0, 1
	for k := 1; k < length; k++ {
		pow *= base
		start += pow
	}
	return start, start + pow*base - 1
}

// sequence generator from an id 0 based id (base whatever length of letters) r,o,y,g,b,v,rr,ro,ry,...,rv,or,oo,....,ov,yr,...,vv,rrr,...
func sequence(letters []byte, id int) []byte {
	val := id
	seq := make([]byte, 0)
	for {
		digit := val % len(letters)
		val = val / len(letters)
		seq = append([]byte{letters[digit]}, seq...)
		if val == 0 {
			break
		}
		val--
	}
	return seq
}

func sequences(letters, pattern []byte) iter.Seq2[int, []byte] {
	seq := make([]byte, len(pattern))
	groups := make([][]byte, 0)
	start, curWild := 0, pattern[0] == wild
	for i, r := range pattern {
		if q := r == wild; q != curWild {
			groups = append(groups, pattern[start:i])
			start, curWild = i, q
		}
	}
	groups = append(groups, pattern[start:])

	seen := make(common.VisitedState[string, bool])

	num := -1
	myYield := func(seq []byte, yield func(int, []byte) bool) bool {
		if seen.Has(string(seq)) {
			return true
		}
		seen.Set(string(seq), true)
		num++
		out := make([]byte, len(seq))
		copy(out, seq)
		return yield(num, out)
	}

	return func(yield func(int, []byte) bool) {
		for targetLen := 1; targetLen <= len(pattern); targetLen++ {
			completedGroups := 0
			startSid, endSid := sidRangeForLen(len(letters), targetLen)
			for sid := startSid; sid <= endSid; sid++ {
				sidSeq := sequence(letters, sid)
				ss := 0
				p := 0
				for g := range completedGroups {
					p += len(groups[g])
				}

				for g := completedGroups; g < len(groups) && p < targetLen; g++ {
					isWild := groups[g][0] == wild
					if !isWild {
						for _, gb := range groups[g] {
							if p >= targetLen {
								break
							}
							seq[p] = gb
							p++
						}
						if g == completedGroups && p >= len(seq[:p]) {
							completedGroups++
						}
					} else {
						if ss == len(sidSeq) {
							break
						}
						take := min(len(sidSeq[ss:]), len(groups[g]))
						if p+take > targetLen {
							take = targetLen - p
						}
						copy(seq[p:p+take], sidSeq[ss:ss+take])
						p += take
						ss += take
					}
				}

				if p == targetLen && !myYield(seq[0:targetLen], yield) {
					return
				}
			}
		}
	}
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

func getLetters(seq []byte) []byte {
	lm := make(map[byte]bool)
	ls := make([]byte, 0, len(seq))
	for _, b := range seq {
		if b != wild {
			if _, exists := lm[b]; !exists {
				lm[b] = true
				ls = append(ls, b)
			}

		}
	}
	if len(ls) == 0 {
		return letters
	}
	return ls
}

package ranges

import "sort"

// Overlaps expects an even len array of multiple ranges (len 4 or more), and returns
// an even length array of overlapping ranges where any two input intervals overlapped
func Overlaps[T Number](ranges []T) []T {
	if len(ranges)%2 != 0 {
		return []T{}
	}
	if len(ranges) == 2 {
		return ranges
	}

	rs := make([][]T, len(ranges)/2)
	for i, r := 0, 0; i < len(ranges); i, r = i+2, r+1 {
		rs[r] = []T{ranges[i], ranges[i+1]}
		if rs[r][1] < rs[r][0] {
			rs[r][0], rs[r][1] = rs[r][1], rs[r][0]
		}
	}

	rc := &Collection[T]{}
	for i := 0; i < len(rs)-1; i++ {
		for j := i + 1; j < len(rs); j++ {
			lo := Max(rs[i][0], rs[j][0])
			hi := Min(rs[i][1], rs[j][1])
			if lo <= hi {
				_, _ = rc.Add(lo, hi)
			}
		}
	}

	if rc.values == nil {
		return []T{}
	}
	return rc.ValuePairs()
}

// Overlaps2 expects an even len array of multiple ranges (len 4 or more), and returns
// an even length array of overlapping ranges with start and end index being the inclusive range boundary
func Overlaps2[T Number](ranges []T) []T {
	if len(ranges)%2 != 0 {
		return []T{}
	}
	if len(ranges) == 2 {
		return ranges
	}

	rs := make([][]T, len(ranges)/2)
	for i, r := 0, 0; i < len(ranges); i, r = i+2, r+1 {
		rs[r] = []T{ranges[i], ranges[i+1]}
		if rs[r][1] < rs[r][0] {
			rs[r][0], rs[r][1] = rs[r][1], rs[r][0]
		}
	}

	type OverlapRange[T Number] struct {
		a, b T
	}
	overlapMap := make(map[OverlapRange[T]]bool)
	for i := 0; i < len(rs)-1; i++ {
		for j := i + 1; j < len(rs); j++ {
			lo := Max(rs[i][0], rs[j][0])
			hi := Min(rs[i][1], rs[j][1])
			if lo <= hi {
				overlapMap[OverlapRange[T]{a: lo, b: hi}] = true
			}
		}
	}

	var overlaps []T
	if len(overlapMap) > 0 {
		overlapRanges := make([]OverlapRange[T], 0, len(overlapMap))
		for overlap := range overlapMap {
			overlapRanges = append(overlapRanges, overlap)
		}
		sort.Slice(overlapRanges, func(i, j int) bool {
			if overlapRanges[i].a < overlapRanges[j].a {
				return true
			} else if overlapRanges[i].a == overlapRanges[j].a {
				return overlapRanges[i].b < overlapRanges[j].b
			}
			return false
		})
		rc := &Collection[T]{}
		for _, overlap := range overlapRanges {
			_, _ = rc.Add(overlap.a, overlap.b)
		}
		overlaps = rc.ValuePairs()
	}

	if overlaps == nil {
		return []T{}
	}
	return overlaps
}

func Min[T Number](x, y T) T {
	if x < y {
		return x
	}
	return y
}

func Max[T Number](x, y T) T {
	if x > y {
		return x
	}
	return y
}

func ArrayEqual[T Number](x, y []T) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

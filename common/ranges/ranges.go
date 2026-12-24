package ranges

/*
Package ranges provides a utility for managing ranges as efficiently as possible.

Ranges keeps track of l and r ranges.  and will merge overlaps when added. l and r are
inclusive so they are part of the range.  adding (l,r) to an empty range adds r-l+1 to the length.
*/

import (
	"sort"

	"github.com/pkg/errors"
)

type Number interface {
	int | int32 | float32 | int64 | uint64 | float64
}

type side int

const (
	leftSide side = iota
	rightSide
)

type el[T Number] struct {
	val T
	s   side
}

type elements[T Number] []el[T]

func (e elements[T]) Len() int {
	return len(e)
}

func (e elements[T]) Less(a, b int) bool {
	if e[a].val < e[b].val {
		return true
	}
	if e[a].val == e[b].val {
		if e[a].s == leftSide && e[b].s == rightSide {
			return true
		}
	}
	return false
}

func (e elements[T]) Swap(a, b int) {
	e[a], e[b] = e[b], e[a]
}

type Collection[T Number] struct {
	values []T
}

func (c *Collection[T]) Clone() *Collection[T] {
	o := new(Collection[T])
	o.values = make([]T, len(c.values))
	copy(o.values, c.values)
	return o
}

func (c *Collection[T]) ValuePairs() []T {
	return c.values
}

func (c *Collection[T]) Len() T {
	var l T
	for i := 0; i < len(c.values); i += 2 {
		l += c.values[i+1] - c.values[i] + 1
	}
	return l
}

// Intersect returns a new collection containing only values present in both c and other.
func (c *Collection[T]) Intersect(other *Collection[T]) *Collection[T] {
	out := new(Collection[T])
	i, j := 0, 0
	for i < len(c.values)-1 && j < len(other.values)-1 {
		al, ar := c.values[i], c.values[i+1]
		bl, br := other.values[j], other.values[j+1]

		lo := al
		if bl > lo {
			lo = bl
		}
		hi := ar
		if br < hi {
			hi = br
		}
		if lo <= hi {
			_, _ = out.Add(lo, hi)
		}

		if ar < br {
			i += 2
		} else {
			j += 2
		}
	}
	return out
}

// Remove l-r from the range (l,r are inclusive). returns the new range, or an error
func (c *Collection[T]) Remove(l, r T) ([]T, error) {
	if r < l {
		return nil, errors.New("right value cannot be less than left value")
	}

	if len(c.values) == 0 {
		return c.values, nil
	}

	values := make([]T, 0, len(c.values)+2)
	for i := 0; i < len(c.values); i += 2 {
		curL, curR := c.values[i], c.values[i+1]
		if r < curL {
			// range is completely after [l, r]
			values = append(values, curL, curR)
		} else if l > curR {
			// range is completely before [l, r]
			values = append(values, curL, curR)
		} else {
			// some overlap with [l, r]
			if l > curL {
				values = append(values, curL, l-1)
			}
			if r < curR {
				values = append(values, r+1, curR)
			}
		}
	}

	c.values = values
	return c.values, nil
}

// SubtractCollection returns a new collection with other subtracted out
func (c *Collection[T]) SubtractCollection(other *Collection[T]) *Collection[T] {
	s := c.Clone()
	for i := 0; i < len(other.values); i += 2 {
		_, _ = s.Remove(other.values[i], other.values[i+1])
	}
	return s
}

// AddCollection returns a new collection with other added to it
func (c *Collection[T]) AddCollection(other *Collection[T]) *Collection[T] {
	s := c.Clone()
	for i := 0; i < len(other.values); i += 2 {
		_, _ = s.Add(other.values[i], other.values[i+1])
	}
	return s
}

// Add adds l,r to the range (l & r are inclusive), returns the new range or an error
func (c *Collection[T]) Add(l, r T) ([]T, error) {
	if r < l {
		return nil, errors.New("right value cannot be less than left value")
	}

	els := make(elements[T], 0, len(c.values)+2)

	if len(c.values) > 0 {
		for i, v := range c.values {
			s := leftSide
			if i%2 == 1 {
				s = rightSide
			}
			els = append(els, el[T]{val: v, s: s})
		}
	}

	els = append(els, el[T]{val: l, s: leftSide})
	els = append(els, el[T]{val: r, s: rightSide})

	sort.Sort(els)

	values := make([]T, 0, len(c.values)+2)

	leftValStack := make([]T, 0, 10)

	for i := 0; i < len(els); i++ {
		if els[i].s == leftSide {
			leftValStack = append(leftValStack, els[i].val)
		} else if els[i].s == rightSide {
			leftVal := leftValStack[len(leftValStack)-1]
			leftValStack = leftValStack[0 : len(leftValStack)-1]
			if len(leftValStack) == 0 {
				rightVal := els[i].val
				if len(values) > 0 {
					if leftVal == values[len(values)-1] || leftVal == values[len(values)-1]+1 {
						values[len(values)-1] = rightVal
						continue
					}
				}
				values = append(values, leftVal)
				values = append(values, rightVal)
			}
		}
	}

	c.values = values

	return values, nil
}

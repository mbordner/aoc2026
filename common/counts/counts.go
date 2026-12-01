package counts

import "sort"

type Counts[K comparable] map[K]int

type ValueCount[K comparable] struct {
	Value K
	Count int
}

func (c Counts[K]) Add(v K) {
	if _, exists := c[v]; !exists {
		c[v] = 0
	}
	c[v]++
}

func (c Counts[K]) Values() []ValueCount[K] {
	values := make([]ValueCount[K], 0, len(c))
	for k, v := range c {
		values = append(values, ValueCount[K]{Value: k, Count: v})
	}
	return values
}

func (c Counts[K]) ValuesAscending() []ValueCount[K] {
	values := c.Values()
	sort.Slice(values, func(i, j int) bool {
		if values[i].Count < values[j].Count {
			return true
		}
		return false
	})
	return values
}

func (c Counts[K]) ValuesDescending() []ValueCount[K] {
	values := c.Values()
	sort.Slice(values, func(i, j int) bool {
		if values[i].Count > values[j].Count {
			return true
		}
		return false
	})
	return values
}

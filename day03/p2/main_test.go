package main

import (
	"fmt"
	"testing"

	"github.com/mbordner/aoc2026/common"
	"github.com/stretchr/testify/assert"
)

func TestCountSquares(t *testing.T) {
	cases := []struct {
		grid     []string
		expected int
	}{
		{
			grid: []string{
				`.#...`,
				`#.#..`,
				`.#...`,
				`.....`,
				`.....`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`#...#`,
				`.....`,
				`.....`,
				`.....`,
				`#...#`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`.#...`,
				`....#`,
				`.....`,
				`#....`,
				`...#.`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`..#..`,
				`.....`,
				`#...#`,
				`.....`,
				`..#..`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`....#..`,
				`.......`,
				`#......`,
				`.......`,
				`......#`,
				`.......`,
				`..#....`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`.#..#`,
				`.....`,
				`.....`,
				`.#..#`,
				`.....`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`.....`,
				`.....`,
				`.##..`,
				`.##..`,
				`.....`,
			},
			expected: 1,
		},
		{
			grid: []string{
				`#.###`,
				`.##.#`,
				`##.##`,
				`.#.#.`,
				`.##.#`,
			},
			expected: 5,
		},

		{
			grid: []string{
				`#..#..#`,
				`.......`,
				`.......`,
				`#..#..#`,
				`.......`,
				`.......`,
				`#..#..#`,
			},
			expected: 6,
		},
		{
			grid: []string{
				`..#....`,
				`....#..`,
				`.#....#`,
				`...#...`,
				`#....#.`,
				`..#....`,
				`....#..`,
			},
			expected: 6,
		},
		{
			grid: []string{
				`#######`,
				`#######`,
				`#######`,
				`#######`,
				`#######`,
				`#######`,
				`#######`,
			},
			expected: 196,
		},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			g := common.ConvertGrid(c.grid)
			s := countSquares(g)
			assert.Equal(t, c.expected, s)
		})
	}
}

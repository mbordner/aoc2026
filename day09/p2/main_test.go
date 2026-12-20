package main

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/mbordner/aoc2026/common"
	"github.com/stretchr/testify/assert"
)

func TestInit(t *testing.T) {

	assert.True(t, TraceConnectors[UL] == ConnectionOpenState{-1, 1, 1, -1})
	assert.True(t, ConnectorsTrace[ConnectionOpenState{-1, 1, 1, -1}] == UL)

	assert.True(t, OppositeDir[DU] == DD)
	assert.True(t, OppositeDir[DR] == DL)
	assert.True(t, OppositeDir[DD] == DU)
	assert.True(t, OppositeDir[DL] == DR)

	cases := []struct {
		dir            ConnectionOrder
		expectedTraces Traces
	}{
		{
			dir:            DU,
			expectedTraces: Traces{V, LL, LR},
		},
		{
			dir:            DR,
			expectedTraces: Traces{H, UL, LL},
		},
		{
			dir:            DD,
			expectedTraces: Traces{V, UL, UR},
		},
		{
			dir:            DL,
			expectedTraces: Traces{H, UR, LR},
		},
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("dir %d", c.dir), func(t *testing.T) {
			traces := ConnectorTraces[c.dir]
			assert.Equal(t, len(traces), len(c.expectedTraces))
			for _, trace := range traces {
				assert.True(t, c.expectedTraces.Has(trace))
			}
		})
	}
}

func TestPossible(t *testing.T) {
	for trace, cos := range TraceConnectors {
		assert.Len(t, possible(cos), 1)
		assert.True(t, possible(cos).Has(trace))
	}
	assert.Len(t, possible(ConnectionOpenState{0, 0, 0, 0}), 6)
	assert.Len(t, possible(ConnectionOpenState{-1, 0, 0, -1}), 1)
	assert.Len(t, possible(ConnectionOpenState{0, -1, -1, 0}), 1)
	assert.Len(t, possible(ConnectionOpenState{-1, -1, 0, 0}), 1)
	assert.Len(t, possible(ConnectionOpenState{0, 0, -1, -1}), 1)
	assert.Len(t, possible(ConnectionOpenState{-1, 1, 1, -1}), 1)
	assert.Len(t, possible(ConnectionOpenState{1, -1, -1, 1}), 1)
	assert.Len(t, possible(ConnectionOpenState{-1, -1, 1, 1}), 1)
	assert.Len(t, possible(ConnectionOpenState{1, 1, -1, -1}), 1)
	assert.Len(t, possible(ConnectionOpenState{0, 0, 1, 0}), 3)
	assert.Len(t, possible(ConnectionOpenState{0, -1, 1, 0}), 2)
}

func TestOpen(t *testing.T) {
	lines := []string{
		`.....`,
		`.#...`,
		`.....`,
		`.....`,
		`.....`,
	}
	g := common.ConvertGrid(lines)

	cases := []struct {
		pos      common.Pos
		expected ConnectionOpenState
	}{
		{
			pos:      common.Pos{Y: 0, X: 0},
			expected: ConnectionOpenState{-1, 0, 0, -1},
		},
		{
			pos:      common.Pos{Y: 1, X: 1},
			expected: ConnectionOpenState{-1, -1, -1, -1},
		},
		{
			pos:      common.Pos{Y: 4, X: 4},
			expected: ConnectionOpenState{0, -1, -1, 0},
		},
		{
			pos:      common.Pos{Y: 0, X: 4},
			expected: ConnectionOpenState{-1, -1, 0, 0},
		},
		{
			pos:      common.Pos{Y: 4, X: 0},
			expected: ConnectionOpenState{0, 0, -1, -1},
		},
	}

	for _, c := range cases {
		t.Run(c.pos.String(), func(t *testing.T) {
			eo := make(EmptyOverlay)
			assert.Equal(t, c.expected, open(g, c.pos, eo))
		})
	}
}

func TestOpen2(t *testing.T) {
	lines := []string{
		`F.7#F7`,
		`L.....`,
		`F..JF.`,
		`L..7..`,
		`F.....`,
		`L.J#LJ`,
	}
	g := common.ConvertGrid(lines)

	cases := []struct {
		pos      common.Pos
		expected ConnectionOpenState
	}{
		{
			pos:      common.Pos{Y: 5, X: 1},
			expected: ConnectionOpenState{-1, 1, -1, 1},
		},
		{
			pos:      common.Pos{Y: 4, X: 5},
			expected: ConnectionOpenState{0, -1, 1, -1},
		},
	}

	for _, c := range cases {
		t.Run(c.pos.String(), func(t *testing.T) {
			eo := make(EmptyOverlay)
			assert.Equal(t, c.expected, open(g, c.pos, eo))
		})
	}
}

func TestCountCycleLength(t *testing.T) {
	cases := []struct {
		lines []string
	}{
		{
			lines: []string{
				`F-7#F7`,
				`L7|FJ|`,
				`FJLJFJ`,
				`L7F7L7`,
				`FJ|L7|`,
				`L-J#LJ`,
			},
		},
		{
			lines: []string{
				`F7F-7F7F-7`,
				`|||FJ||L7|`,
				`||||FJL-J|`,
				`|LJLJF---J`,
				`L--7#L---7`,
				`F--JF-7F7|`,
				`|F7#L7||||`,
				`|||F7|LJLJ`,
				`|||||L---7`,
				`LJLJL----J`,
			},
		},
	}

	for i, c := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			g := common.ConvertGrid(c.lines)
			eo := make(EmptyOverlay)
			count := countCycleLength(g, common.Pos{}, eo)
			rows, cols := g.Dimensions()
			expected := rows*cols - len(g.Find(Wall))
			assert.Equal(t, expected, count)
		})
	}
}

func TestScore(t *testing.T) {

	cases := []struct {
		expected int
		lines    []string
	}{
		{
			expected: 50104,
			lines: []string{
				`F-7`,
				`|#|`,
				`L-J`,
			},
		},
		{
			expected: 290521,
			lines: []string{
				`F-7#F7`,
				`L.....`,
				`F..JF.`,
				`L..7..`,
				`F.....`,
				`L-J#LJ`,
			},
		},
		{
			expected: 662985,
			lines: []string{
				`F-7#F7`,
				`L7|FJ|`,
				`FJLJFJ`,
				`L7F7L7`,
				`FJ|L7|`,
				`L-J#LJ`,
			},
		},
		{
			expected: 2663193,
			lines: []string{
				`F7F-7F7F-7`,
				`|||FJ||L7|`,
				`||||FJL-J|`,
				`|LJLJF---J`,
				`L--7#L---7`,
				`F--JF-7F7|`,
				`|F7#L7||||`,
				`|||F7|LJLJ`,
				`|||||L---7`,
				`LJLJL----J`,
			},
		},
		{
			expected: 1853455,
			lines: []string{
				`F7F-.....7`,
				`|||F..|L..`,
				`..||FJL-..`,
				`...LJF-..J`,
				`L..7#L..-7`,
				`F..JF-.F7|`,
				`|F7#L..|||`,
				`|||F...JLJ`,
				`||||..---7`,
				`LJLJL----J`,
			},
		},
	}

	for i, c := range cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			eo := make(EmptyOverlay)
			s := score(common.ConvertGrid(c.lines), eo)
			assert.Equal(t, c.expected, s)
		})
	}
}

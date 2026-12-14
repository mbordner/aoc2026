package main

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/mbordner/aoc2026/common"
	"github.com/stretchr/testify/assert"
)

func TestInit(t *testing.T) {

	assert.True(t, TraceConnectors[UL] == ConnectionOpenState{false, true, true, false})
	assert.True(t, ConnectorsTrace[ConnectionOpenState{false, true, true, false}] == UL)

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
	assert.Len(t, possible(ConnectionOpenState{true, true, true, true}), 6)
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
			expected: ConnectionOpenState{false, true, true, false},
		},
		{
			pos:      common.Pos{Y: 1, X: 1},
			expected: ConnectionOpenState{false, false, false, false},
		},
		{
			pos:      common.Pos{Y: 4, X: 4},
			expected: ConnectionOpenState{true, false, false, true},
		},
		{
			pos:      common.Pos{Y: 0, X: 4},
			expected: ConnectionOpenState{false, false, true, true},
		},
		{
			pos:      common.Pos{Y: 4, X: 0},
			expected: ConnectionOpenState{true, true, false, false},
		},
	}

	for _, c := range cases {
		t.Run(c.pos.String(), func(t *testing.T) {
			assert.Equal(t, c.expected, open(g, c.pos))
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
			expected: ConnectionOpenState{false, true, false, true},
		},
	}

	for _, c := range cases {
		t.Run(c.pos.String(), func(t *testing.T) {
			assert.Equal(t, c.expected, open(g, c.pos))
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
			s := score(common.ConvertGrid(c.lines))
			assert.Equal(t, c.expected, s)
		})
	}
}

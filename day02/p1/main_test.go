package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDistances(t *testing.T) {

	cases := []struct {
		instructions string
		expected     int
	}{
		{
			instructions: `obbvb`,
			expected:     16,
		},
		{
			instructions: `roygbv`,
			expected:     11,
		},
		{
			instructions: `vbgyor`,
			expected:     30,
		},
		{
			instructions: `vvvvvv`,
			expected:     35,
		},
	}

	for _, c := range cases {
		t.Run(c.instructions, func(t *testing.T) {
			d := distance([]byte(c.instructions))
			assert.Equal(t, c.expected, d)
		})
	}
}

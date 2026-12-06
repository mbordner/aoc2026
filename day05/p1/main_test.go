package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOct(t *testing.T) {
	cases := []struct {
		num      int64
		expected int64
	}{
		{num: 8, expected: 10},
		{num: 83, expected: 123},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%d", c.num), func(t *testing.T) {
			assert.Equal(t, c.expected, oct(c.num))
		})
	}
}

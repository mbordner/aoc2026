package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBefore(t *testing.T) {
	assert.Equal(t, `oygbvr`, string(before('r')))
	assert.Equal(t, `roygbv`, string(before('v')))
	assert.Equal(t, `bvroyg`, string(before('g')))
}

func TestRearrange(t *testing.T) {
	assert.Equal(t, `rvvvbg`, string(rearrange([]byte(`vrvbvg`))))
}

func TestRearrangeDistance(t *testing.T) {
	assert.Equal(t, 33, distance(rearrange([]byte(`vrvbvg`))))
	assert.Equal(t, 55, distance(rearrange([]byte(`groovyyoyo`))))
	assert.Equal(t, 103, distance(rearrange([]byte(`roygbvroygbvroygbv`))))
}

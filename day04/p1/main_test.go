package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSequence(t *testing.T) {

	cases := []struct {
		id       int
		expected string
	}{
		{
			id:       0,
			expected: `r`,
		},
		{
			id:       1,
			expected: `o`,
		},
		{
			id:       5,
			expected: `v`,
		},
		{
			id:       6,
			expected: `rr`,
		},
		{
			id:       12,
			expected: `or`,
		},
		{
			id:       13,
			expected: `oo`,
		},
		{
			id:       18,
			expected: `yr`,
		},
		{
			id:       35,
			expected: `bv`,
		},
		{
			id:       36,
			expected: `vr`,
		},
		{
			id:       37,
			expected: `vo`,
		},
		{
			id:       41,
			expected: `vv`,
		},
		{
			id:       42,
			expected: `rrr`,
		},
		{
			id:       (6 + 6*6 + 6*6*6) - 1,
			expected: `vvv`,
		},
		{
			id:       maxSidId(letters, 4) - 1,
			expected: `vvvv`,
		},
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("%d", c.id), func(t *testing.T) {
			seq := sequence(letters, c.id)
			assert.Equal(t, c.expected, string(seq))
		})
	}

}

func TestSequences(t *testing.T) {
	pattern := []byte(`r?o??y`)
	wildLetters := getLetters(pattern)
	assert.Equal(t, `roy`, string(wildLetters))

	expected := `r
rr
rro
ro
roo
ry
ryo
rror
rrory
rroo
rrooy
rroy
rroyy
roor
roory
rooo
roooy
rooy
rooyy
ryor
ryory
ryoo
ryooy
ryoy
ryoyy
rrorr
rrorry
rroro
rroroy
rroryy
rroor
rroory
rrooo
rroooy
rrooyy
rroyr
rroyry
rroyo
rroyoy
rroyyy
roorr
roorry
rooro
rooroy
rooryy
rooor
rooory
roooo
rooooy
roooyy
rooyr
rooyry
rooyo
rooyoy
rooyyy
ryorr
ryorry
ryoro
ryoroy
ryoryy
ryoor
ryoory
ryooo
ryoooy
ryooyy
ryoyr
ryoyry
ryoyo
ryoyoy
ryoyyy`

	testSequences := strings.Split(expected, "\n")

	for i, seq := range sequences(wildLetters, pattern) {
		assert.Equal(t, testSequences[i], string(seq))
	}
}

func TestMatches(t *testing.T) {
	assert.True(t, matches([]byte(`rgb`), []byte(`rgbrgbrgbrgb`)))
}

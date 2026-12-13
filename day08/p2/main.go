package main

import (
	"fmt"
	"math"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

var (
	reData = regexp.MustCompile(`Seed: (\w+)\nPassword start: (\d+)\nPassword length: (\d+)`)
)

func main() {
	offset := 100000000000000
	data := getData("../data.txt")
	data.Start += offset

	password := make([]byte, data.Length)
	for p := range len(password) {
		password[p] = char(data.Start+p, []byte(data.Seed))
	}

	fmt.Println(string(password))
}

/*

after each step completes, length of sequence = len(seed) + 1 + 2 + 3 + ... + s

which is:
len(seed) + s(s+1) * 1/2

at each step s we are taking s characters from position s, reversing them and appending to the sequence

if we want to know character at position p..
if p < len(seed), then the character is seed[p]

if p >= len(seed) ..
before step s ran, the string had length: len(seed) + (s-1)s * 1/2
after step s finishes, the string has length: len(seed) + s(s+1) * 1/2

so position p was appended in step s it is > len(seed) + (s-1)s * 1/2
and p <= len(seed) + s(s+1) * 1/2

quadratic formula

x = ( -b + sqrt(b*b - 4*a*c) ) / 2*a
and
x = ( -b - sqrt(b*b - 4*a*c) ) / 2*a

s*s -s + 2*len(seed) < p <= s*s + s + 2*len(seed)

s*s + s + 2*(len(seed)-p) >= 0

===

before step s began, string had length

len_prev = len(seed) + (s-1)*s*1/2
step s took s chars starting at s.. and following positions
s, s+1, .. , 2s-1
appended them in reverse order..
2s-1, 2s-2, .., s+1, s

i = index into new block,  then
i = p - len_prev
( if i == 1, it comes from 2s-1,  and when i == s, the position is s )

prev_pos = 2s - i = s + (s-i)

===

char(p, seed):
	if p <= len(seed)
		return seed[p-1]

	//s = ceil( ( -1 + sqrt(1 - 4*1*2*(len(seed) - p) ) / 2 )
	s = ceil((-1 + sqrt(1 - 8*(len(seed)-p)))/2)
	//len_before = seed_len + (s-1) * 2 / 2
	i = p - seed_len + (s-1) * 2 / 2
	// prev_pos = 2 * s - i
	return char(2*s-i, seed)
*/

// p is 1 based
func char(p int, seed []byte) byte {
	if p <= len(seed) {
		return seed[p-1]
	}
	s := int(math.Ceil((float64(-1) + math.Sqrt(float64(1-8*(len(seed)-p)))) / float64(2)))
	i := p - (len(seed) + (s-1)*s/2)
	return char(2*s-i, seed)
}

type Data struct {
	Seed   string
	Start  int
	Length int
}

func getData(filename string) *Data {

	d := Data{}
	content := files.MustGetContent(filename)
	matches := reData.FindStringSubmatch(string(content))
	if matches != nil && len(matches) == 4 {
		d.Seed = matches[1]
		d.Start = common.IntVal[int](matches[2])
		d.Length = common.IntVal[int](matches[3])
	}

	return &d
}

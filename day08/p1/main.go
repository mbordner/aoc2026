package main

import (
	"container/list"
	"fmt"
	"regexp"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

var (
	reData = regexp.MustCompile(`Seed: (\w+)\nPassword start: (\d+)\nPassword length: (\d+)`)
)

func main() {
	data := getData("../data.txt")
	fmt.Println(data.Password())
}

type Data struct {
	Seed   string
	Start  int
	Length int
}

func (d *Data) Password() string {
	gen := list.New()
	for p := range len(d.Seed) {
		gen.PushBack(d.Seed[p])
	}
	l := gen.Len()
	step := 0
	for {
		t := list.New()
		n := gen.Front()
		for _ = range step {
			n = n.Next()
		}
		for s := 0; s <= step; s++ {
			t.PushFront(n.Value)
			n = n.Next()
		}
		n = t.Front()
		for n != nil && l < d.Start+d.Length-1 {
			gen.PushBack(n.Value)
			l++
			n = n.Next()
		}
		if l == d.Start+d.Length-1 {
			password := make([]byte, d.Length)
			n = gen.Back()
			for p := len(password) - 1; p >= 0; p-- {
				password[p] = n.Value.(byte)
				n = n.Prev()
			}
			return string(password)
		} /* else {
			v := make([]byte, 0, gen.Len())
			n = gen.Front()
			for n != nil {
				v = append(v, n.Value.(byte))
				n = n.Next()
			}
			fmt.Println("after step:", step+1, "gen is:", string(v))
		}*/
		step++
	}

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

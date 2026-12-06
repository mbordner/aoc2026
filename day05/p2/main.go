package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mbordner/aoc2026/common"
	"github.com/mbordner/aoc2026/common/files"
)

var (
	reButton = regexp.MustCompile(`(\[(.*?)\])`)
	reSwitch = regexp.MustCompile(`(\d+)->(\d+)`)
)

type ButtonType int

const (
	NumberButton ButtonType = iota
	MultiplyButton
	DivideButton
	ReplaceButton
	OctButton
	BackspaceButton
)

type Button struct {
	buttonType ButtonType
	display    string
}

func (b *Button) String() string {
	return fmt.Sprintf("[%s]", b.display)
}

func main() {
	buttons := getButtons(string(files.MustGetContent("../data.txt")))

	visited := make(common.VisitedState[int64, bool])

	queue := make(common.Queue[int64], 0, 1000)
	queue.Enqueue(0)
	visited[0] = true

	for !queue.Empty() {

		cur := *(queue.Dequeue())

		for _, b := range buttons {

			val := pressValue(cur, []*Button{b})
			display := fmt.Sprintf("%d", val)
			if len(display) <= 4 && !visited.Has(val) {
				visited.Set(val, true)
				queue.Enqueue(val)
			}
		}

	}

	sum := int64(0)
	for v := range visited {
		sum += v
	}

	fmt.Println("sum:", sum)
}

func pressValue(value int64, combo []*Button) int64 {
	for _, b := range combo {
		switch b.buttonType {
		case NumberButton:
			val := common.IntVal[int64](b.display)
			if value == 0 {
				value = val
			} else {
				value = common.IntVal[int64](fmt.Sprintf("%d%d", value, val))
			}
		case MultiplyButton:
			val := common.IntVal[int64](b.display[1:])
			value *= val
		case DivideButton:
			val := common.IntVal[int64](b.display[1:])
			value /= val
		case ReplaceButton:
			matches := reSwitch.FindStringSubmatch(b.display)
			val := fmt.Sprintf("%d", value)
			val = strings.Replace(val, matches[1], matches[2], -1)
			value = common.IntVal[int64](val)
		case OctButton:
			value = oct(value)
		case BackspaceButton:
			val := fmt.Sprintf("%d", value)
			if len(val) == 1 {
				value = 0
			} else {
				value = common.IntVal[int64](val[0 : len(val)-1])
			}
		}
	}

	return value
}

func getButtons(l string) []*Button {
	matches := reButton.FindAllStringSubmatch(l, -1)
	buttons := make([]*Button, 0, len(matches))
	for _, m := range matches {
		display := m[2]
		var buttonType ButtonType
		if display == "oct" {
			buttonType = OctButton
		} else if display == "bksp" {
			buttonType = BackspaceButton
		} else if display[0] == '*' {
			buttonType = MultiplyButton
		} else if display[0] == '/' {
			buttonType = DivideButton
		} else if reSwitch.MatchString(display) {
			buttonType = ReplaceButton
		}
		button := &Button{buttonType: buttonType, display: display}
		buttons = append(buttons, button)
	}
	return buttons
}

func oct(n int64) int64 {
	var digits []int64
	for n > 0 {
		rem := n % 8
		digits = append(digits, rem)
		n /= 8
	}
	o := int64(0)
	for e, d := range digits {
		o += d * pow(10, int64(e))
	}
	return o
}

func pow(n, e int64) int64 {
	if e == 0 {
		return 1
	}
	p := n
	for i := int64(2); i <= e; i++ {
		p *= n
	}
	return p
}

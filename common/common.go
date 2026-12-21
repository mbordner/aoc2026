package common

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func PopulateStringCombinationsAtLength(results map[string]bool, pickChars string, prefix string, length int) {
	if length == 0 {
		results[prefix] = true
		return
	}

	for i := 0; i < len(pickChars); i++ {
		nextPrefix := prefix + string(pickChars[i])
		PopulateStringCombinationsAtLength(results, pickChars, nextPrefix, length-1)
	}
}

type Anything interface{}

// PermutationsRange returns all permutations (order matters) of elements from items
// with lengths from minLen up to maxLen (inclusive), without repeating elements.
func PermutationsRange[T any](items []T, minLen, maxLen int) [][]T {
	var result [][]T
	if len(items) == 0 || maxLen < minLen || maxLen <= 0 {
		return result
	}
	if minLen < 0 {
		minLen = 0
	}
	if maxLen > len(items) {
		maxLen = len(items)
	}

	used := make([]bool, len(items))
	var current []T

	var backtrack func()
	backtrack = func() {
		if len(current) >= minLen && len(current) <= maxLen {
			perm := make([]T, len(current))
			copy(perm, current)
			result = append(result, perm)
		}
		if len(current) == maxLen {
			return
		}

		for i := 0; i < len(items); i++ {
			if used[i] {
				continue
			}
			used[i] = true
			current = append(current, items[i])
			backtrack()
			current = current[:len(current)-1]
			used[i] = false
		}
	}

	backtrack()
	return result
}

// PermutationsWithRepeatsRange returns all permutations (order matters) of elements
// from items with lengths from minLen up to maxLen (inclusive), allowing repeats.
func PermutationsWithRepeatsRange[T any](items []T, minLen, maxLen int) [][]T {
	var result [][]T
	if len(items) == 0 || maxLen < minLen || maxLen <= 0 {
		return result
	}
	if minLen < 0 {
		minLen = 0
	}

	var current []T
	var backtrack func()
	backtrack = func() {
		if len(current) >= minLen && len(current) <= maxLen {
			perm := make([]T, len(current))
			copy(perm, current)
			result = append(result, perm)
		}
		if len(current) == maxLen {
			return
		}

		for i := 0; i < len(items); i++ {
			current = append(current, items[i])
			backtrack()
			current = current[:len(current)-1]
		}
	}

	backtrack()
	return result
}

func CombinationsWithRepeatsRange[T any](items []T, minLen, maxLen int) [][]T {
	var result [][]T
	if len(items) == 0 || maxLen < minLen || maxLen <= 0 {
		return result
	}
	if minLen < 0 {
		minLen = 0
	}

	var current []T
	var backtrack func(start int)
	backtrack = func(start int) {
		if len(current) >= minLen && len(current) <= maxLen {
			combo := make([]T, len(current))
			copy(combo, current)
			result = append(result, combo)
		}
		if len(current) == maxLen {
			return
		}

		for i := start; i < len(items); i++ {
			current = append(current, items[i])
			backtrack(i) // allow reusing items[i] and later items
			current = current[:len(current)-1]
		}
	}

	backtrack(0)
	return result
}

func CombinationsRange[T any](items []T, minLen, maxLen int) [][]T {
	var result [][]T
	if len(items) == 0 || maxLen < minLen || maxLen <= 0 {
		return result
	}
	if minLen < 0 {
		minLen = 0
	}
	if maxLen > len(items) {
		maxLen = len(items)
	}

	var current []T
	var backtrack func(start int)
	backtrack = func(start int) {
		if len(current) >= minLen && len(current) <= maxLen {
			combo := make([]T, len(current))
			copy(combo, current)
			result = append(result, combo)
		}
		if len(current) == maxLen {
			return
		}

		for i := start; i < len(items); i++ {
			current = append(current, items[i])
			backtrack(i + 1)
			current = current[:len(current)-1]
		}
	}

	backtrack(0)
	return result
}

func GetPairSets[T Anything](elements []T) [][]T {
	values := make([][]T, 0, len(elements)*(len(elements)-1)/2)
	for i := 0; i < len(elements)-1; i++ {
		for j := i + 1; j < len(elements); j++ {
			values = append(values, []T{elements[i], elements[j]})
		}
	}
	return values
}

func CartesianProduct[T any](sets [][]T) [][]T {
	result := [][]T{{}}

	for _, set := range sets {
		temp := [][]T{}
		for _, x := range set {
			for _, r := range result {
				temp = append(temp, append(r, x))
			}
		}
		result = temp
	}

	return result
}

func FilterArray[T comparable](array []T, exclude []T) []T {
	ex := make(map[T]bool)
	for _, x := range exclude {
		ex[x] = true
	}

	values := make([]T, 0, len(array))

	for _, v := range array {
		if _, e := ex[v]; !e {
			values = append(values, v)
		}
	}

	return values
}

type IntNumber interface {
	int | int32 | int64
}

func Min[T IntNumber](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T IntNumber](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Abs[T IntNumber](v T) T {
	if v >= 0 {
		return v
	}
	return T(-1) * v
}

type Grid [][]byte

func NewGrid(fill byte, rows, columns int) Grid {
	g := make(Grid, rows)
	for r := range rows {
		g[r] = make([]byte, columns)
		for c := range columns {
			g[r][c] = fill
		}
	}
	return g
}

func (g Grid) FillPos(fill byte, p Pos) {
	g[p.Y][p.X] = fill
}

func (g Grid) FillLinePoints(fill byte, line GridLine) {
	g.FillPos(fill, line.P2)
	g.FillPos(fill, line.P1)
}

type Pos struct {
	Y int
	X int
}

type GridLine struct {
	P1, P2 Pos
}

func NewGridLine(p1, p2 Pos) GridLine {
	if p1 == p2 {
		panic("not a line")
	}
	if p1.X < p2.X {
		return GridLine{p1, p2}
	} else if p2.X < p1.X {
		return GridLine{p2, p1}
	}
	if p1.Y < p2.Y {
		return GridLine{p1, p2}
	}
	return GridLine{p2, p1}
}

func (g GridLine) GridVector() GridLine {
	gl := GridLine{P1: Pos{0, 0}, P2: Pos{X: g.P2.X - g.P1.X, Y: g.P2.Y - g.P1.Y}}
	return gl
}

func (p Pos) Dis(o Pos) int {
	return Abs(p.X-o.X) + Abs(p.Y-o.Y)
}

func (p Pos) Add(o Pos) Pos {
	return Pos{Y: p.Y + o.Y, X: p.X + o.X}
}

func (p Pos) Sub(o Pos) Pos {
	return Pos{Y: p.Y - o.Y, X: p.X - o.X}
}

func (p Pos) Scale(s int) Pos {
	return Pos{Y: p.Y * s, X: p.X * s}
}

type TransformOptions struct {
	Rotation   int
	FlipX      bool
	FlipY      bool
	TranslateX int
	TranslateY int
}

func (p Pos) Transform(size int, options TransformOptions) Pos {
	x, y := p.X, p.Y
	for range options.Rotation {
		x, y = size-1-y, x
	}
	if options.FlipX {
		x = size - 1 - x
	}
	if options.FlipY {
		y = size - 1 - y
	}
	return Pos{X: x + options.TranslateX, Y: y + options.TranslateY}
}

type PosDelta Pos

var (
	DN = Pos{Y: -1, X: 0}
	DU = DN
	DE = Pos{Y: 0, X: 1}
	DR = DE
	DS = Pos{Y: 1, X: 0}
	DD = DS
	DW = Pos{Y: 0, X: -1}
	DL = DW

	DUL = Pos{Y: -1, X: -1}
	DUR = Pos{Y: -1, X: 1}
	DDL = Pos{Y: 1, X: -1}
	DDR = Pos{Y: 1, X: 1}

	AdjacentDirs            = Positions{DU, DR, DD, DL}
	AdjacentWithCornersDirs = Positions{DUL, DU, DUR, DR, DDR, DD, DDL, DL}
)

func (p Pos) String() string {
	return fmt.Sprintf("{%d,%d}", p.X, p.Y)
}

func (p Pos) OppositeDir() Pos {
	switch p {
	case DN:
		return DS
	case DU:
		return DD
	case DE:
		return DW
	case DR:
		return DL
	case DS:
		return DN
	case DD:
		return DU
	case DW:
		return DE
	case DL:
		return DR
	}
	return p
}

func (p Pos) Adjacent() Positions {
	ap := make(Positions, len(AdjacentDirs))
	for i, dir := range AdjacentDirs {
		ap[i] = p.Add(dir)
	}
	return ap
}

func (p Pos) AdjacentWithCorners() Positions {
	ap := make(Positions, len(AdjacentWithCornersDirs))
	for i, dir := range AdjacentWithCornersDirs {
		ap[i] = p.Add(dir)
	}
	return ap
}

type Positions []Pos

func (p Positions) ExtentsArea() uint64 {
	min, max := p.Extents()
	dy := max.Y - min.Y + 1
	dx := max.X - min.X + 1
	return uint64(dy * dx)
}

func (p Positions) Extents() (Pos, Pos) {
	var min, max Pos = p[0], p[0]
	for i := 1; i < len(p); i++ {
		o := p[i]
		if o.Y < min.Y {
			min.Y = o.Y
		}
		if o.X < min.X {
			min.X = o.X
		}
		if o.Y > max.Y {
			max.Y = o.Y
		}
		if o.X > max.X {
			max.X = o.X
		}
	}
	return min, max
}

func (g Grid) Neighbors(x, y int) Positions {
	positions := make(Positions, 0, 8)

	for j := y - 1; j <= y+1; j++ {
		for i := x - 1; i <= x+1; i++ {
			if !(j == y && i == x) { // don't add x,y
				if j >= 0 && j < len(g) && i >= 0 && i < len(g[j]) {
					positions = append(positions, Pos{j, i})
				}
			}
		}
	}

	return positions
}

func (g Grid) Find(b byte) Positions {
	rows, cols := g.Dimensions()
	positions := make(Positions, 0, rows*cols)
	for r := range rows {
		for c := range cols {
			if g[r][c] == b {
				positions = append(positions, Pos{Y: r, X: c})
			}
		}
	}
	return positions
}

func (g Grid) Clone() Grid {
	og := make(Grid, len(g))
	for y := range g {
		og[y] = make([]byte, len(g[y]))
		copy(og[y], g[y])
	}
	return og
}

func (g Grid) NeighborPositions(p Pos) Positions {
	return g.Neighbors(p.X, p.Y)
}

func (g Grid) Set(p Pos, v byte) {
	g[p.Y][p.X] = v
}

func (g Grid) Val(p Pos) byte {
	return g[p.Y][p.X]
}

func (g Grid) Contains(x, y int) bool {
	if y >= 0 && y < len(g) && x >= 0 && x < len(g[y]) {
		return true
	}
	return false
}

func (g Grid) Dimensions() (int, int) {
	return len(g), len(g[0])
}

func (g Grid) ContainsPos(p Pos) bool {
	return g.Contains(p.X, p.Y)
}

func (g Grid) String() string {
	lines := make([]string, len(g))
	for y, row := range g {
		lines[y] = string(row)
	}
	return strings.Join(lines, "\n")
}

func (g Grid) Print() {
	fmt.Println(g.String())
}

func ConvertGrid(lines []string) Grid {
	grid := make(Grid, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	return grid
}

type PrevLinkState[S comparable, Action any] struct {
	prev   S
	action Action
}

func (pls PrevLinkState[S, Action]) Action() Action {
	return pls.action
}

func (pls PrevLinkState[S, Action]) Prev() S {
	return pls.prev
}

type PreviousState[S comparable, Action any] map[S]PrevLinkState[S, Action]

func (ps PreviousState[S, Action]) Link(state S, prev S, action Action) {
	ps[state] = PrevLinkState[S, Action]{prev: prev, action: action}
}

func (ps PreviousState[S, Action]) GetActions(start S, goal S) []PrevLinkState[S, Action] {
	var actions []PrevLinkState[S, Action]
	p := ps[goal]
	for ; p.prev != start; p = ps[p.prev] {
		actions = append([]PrevLinkState[S, Action]{p}, actions...)
	}
	return append([]PrevLinkState[S, Action]{p}, actions...)
}

type VisitedState[S comparable, V any] map[S]V

func (vs VisitedState[S, V]) Has(s S) bool {
	_, e := vs[s]
	return e
}

func (vs VisitedState[S, V]) Get(s S) V {
	return vs[s]
}

func (vs VisitedState[S, V]) Remove(s S) {
	delete(vs, s)
}

func (vs VisitedState[S, V]) Set(s S, v V) {
	vs[s] = v
}

type Queue[T any] []T

func (q *Queue[T]) Enqueue(s T) {
	*q = append(*q, s)
}

func (q *Queue[T]) Empty() bool {
	return len(*q) == 0
}

func (q *Queue[T]) Dequeue() *T {
	if !q.Empty() {
		s := (*q)[0]
		*q = (*q)[1:]
		return &s
	}
	return nil
}

type Stack[T any] []T

func (s *Stack[T]) Len() int {
	return len(*s)
}

func (s *Stack[T]) Push(v T) {
	*s = append(*s, v)
}

func (s *Stack[T]) Peek() *T {
	if !s.Empty() {
		v := (*s)[len(*s)-1]
		return &v
	}
	return nil
}

func (s *Stack[T]) Empty() bool {
	return len(*s) == 0
}

func (s *Stack[T]) Pop() *T {
	if !s.Empty() {
		v := (*s)[len(*s)-1]
		*s = (*s)[:len(*s)-1]
		return &v
	}
	return nil
}

type PosContainer map[Pos]bool

func (pc PosContainer) Has(p Pos) bool {
	if b, e := pc[p]; e {
		return b
	}
	return false
}

func (pc PosContainer) Len() int {
	l := 0
	for _, b := range pc {
		if b {
			l++
		}
	}
	return l
}

func (pc PosContainer) Extents() (Pos, Pos) {
	var minP, maxP Pos
	if len(pc) > 0 {
		for p, b := range pc {
			if b {
				minP, maxP = p, p
				break
			}
		}
		for p, b := range pc {
			if b {
				if p.X < minP.X {
					minP.X = p.X
				}
				if p.X > maxP.X {
					maxP.X = p.X
				}
				if p.Y < minP.Y {
					minP.Y = p.Y
				}
				if p.Y > maxP.Y {
					maxP.Y = p.Y
				}
			}
		}
	}
	return minP, maxP
}

type PosMapper[T any] map[Pos]T

func (v PosMapper[T]) Has(p Pos) bool {
	_, e := v[p]
	return e
}

type PosLinker map[Pos]Pos

func Filter[T comparable](values []T, value T) []T {
	vs := make([]T, 0, len(values))
	for _, v := range values {
		if v != value {
			vs = append(vs, v)
		}
	}
	return vs
}

func Dedupe[T comparable](values []T) []T {
	vm := make(map[T]bool)
	for _, v := range values {
		vm[v] = true
	}
	vs := make([]T, 0, len(values))
	for v := range vm {
		vs = append(vs, v)
	}
	return vs
}

func ByteCharToInt(char byte) int {
	return int(char - '0')
}

func StrToInt(str string) int {
	return int(StrToInt64(str))
}

func StrToInt64(str string) int64 {
	val, _ := strconv.ParseInt(str, 10, 64)
	return val
}

func HashString(data []byte) string {
	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

type RepeatingByteStat struct {
	b byte
	i int
	c int
}

func GetRepeatingByteStats(s string, min int) []RepeatingByteStat {

	rbs := make([]RepeatingByteStat, 0, 10)

	last := s[0]
	count := 0
	for i := 1; i < len(s); i++ {
		if s[i] == last {
			if count == 0 {
				count = 2
			} else {
				count++
			}
		} else if count > 0 {
			if count >= min {
				rbs = append(rbs, RepeatingByteStat{b: last, i: i - count, c: count})
			}
			count = 0
		}
		last = s[i]
	}

	if count >= min {
		rbs = append(rbs, RepeatingByteStat{b: last, i: len(s) - count, c: count})
	}

	return rbs
}

var (
	ReDigits = regexp.MustCompile(`-?\d+`)
)

type Ints interface {
	int | int32 | int64 | uint | uint32 | uint64
}

func IntVal[T Ints](strVal string) T {
	v, _ := strconv.ParseInt(strVal, 10, 64)
	val := T(v)
	return val
}

func IntVals[T Ints](strVals string) []T {
	tokens := ReDigits.FindAllString(strVals, -1)
	vals := make([]T, len(tokens), len(tokens))
	for i, t := range tokens {
		vals[i] = IntVal[T](t)
	}
	return vals
}

func StrFromVals[T Ints](vals []T) string {
	strs := make([]string, len(vals))
	for i, v := range vals {
		strs[i] = strconv.FormatInt(int64(v), 10)
	}
	return strings.Join(strs, ",")
}

func CloneVals[T any](vals []T) []T {
	c := make([]T, len(vals))
	copy(c, vals)
	return c
}

func Reverse[T any](a []T) []T {
	b := CloneVals(a)
	lh := len(a) / 2
	for i, j := 0, len(b)-1; i < lh; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return b
}

func MapSlice[In, Out any](s []In, fn func(int, In) Out) []Out {
	out := make([]Out, len(s))
	for i, v := range s {
		out[i] = fn(i, v)
	}
	return out
}

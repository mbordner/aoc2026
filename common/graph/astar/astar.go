package astar

import (
	"container/heap"
	"iter"
)

type Node[S any, A any] struct {
	State    S
	G, H     int
	Action   A
	Previous *Node[S, A]
}

func (n *Node[S, A]) F() int {
	return n.G + n.H
}

// PriorityQueue implements heap.Interface for *Node[S,A]
type PriorityQueue[S any, A any] []*Node[S, A]

func (pq *PriorityQueue[S, A]) Len() int           { return len(*pq) }
func (pq *PriorityQueue[S, A]) Less(i, j int) bool { return (*pq)[i].F() < (*pq)[j].F() }
func (pq *PriorityQueue[S, A]) Swap(i, j int)      { (*pq)[i], (*pq)[j] = (*pq)[j], (*pq)[i] }

func (pq *PriorityQueue[S, A]) Push(x any) {
	*pq = append(*pq, x.(*Node[S, A]))
}

func (pq *PriorityQueue[S, A]) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

// StateMemory is defined by S(state), C (comparable version) if S is not comparable, and A is an action from one state to next
type StateMemory[S any, C comparable, A any] interface {
	InitialState() S
	HasVisitedState(state C) bool
	SetVisitedState(state C, visited bool)
	NextStatesFrom(state S) iter.Seq2[S, A]
	IsGoalState(state S) bool
	Heuristic(state S) int
	ConvertToComparable(state S) C
}

type GScoreMap[C comparable] map[C]int

type Path[S any, A any] struct {
	State  S
	Action A
}

func Search[S any, C comparable, A any](memory StateMemory[S, C, A]) []Path[S, A] {

	initialState := memory.InitialState()

	openSet := &PriorityQueue[S, A]{}
	heap.Init(openSet)
	heap.Push(openSet, &Node[S, A]{
		State: initialState,
		G:     0,
		H:     memory.Heuristic(initialState),
	})

	initialStateComparable := memory.ConvertToComparable(initialState)
	gScore := GScoreMap[C]{initialStateComparable: 0}

	for openSet.Len() > 0 {
		current := heap.Pop(openSet).(*Node[S, A])

		if memory.IsGoalState(current.State) {
			var path []Path[S, A]
			for n := current; n != nil; n = n.Previous {
				path = append(path, Path[S, A]{State: n.State, Action: n.Action})
			}
			// reverse the slice so it goes start -> goal
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path
		}

		comparableState := memory.ConvertToComparable(current.State)

		if memory.HasVisitedState(comparableState) {
			continue
		}

		memory.SetVisitedState(comparableState, true)

		for nextState, action := range memory.NextStatesFrom(current.State) {
			nextStateComparable := memory.ConvertToComparable(nextState)
			tentativeG := current.G + 1

			prevG, exists := gScore[nextStateComparable]

			if !exists || tentativeG < prevG {
				gScore[nextStateComparable] = tentativeG
				heap.Push(openSet, &Node[S, A]{
					State:    nextState,
					G:        tentativeG,
					H:        memory.Heuristic(nextState),
					Previous: current,
					Action:   action,
				})
			}
		}

	}

	return nil // no path found
}

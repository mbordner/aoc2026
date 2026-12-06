package graph

import "fmt"

type NodeValue struct {
	Node              *Node
	Value             float64
	PreviousNode      *Node
	PreviousNodeValue *NodeValue
	EdgeTaken         *Edge
}

type TraversableNodeFunction func(n *Node) bool
type TraversableEdgeFunction func(e *Edge) bool

type EdgeNodeValueFunction func(e *Edge, nv NodeValue) float64

type VisitedNodes []*Node

type PosNodeMap[V comparable] map[V]*Node

func (vn VisitedNodes) Contains(n *Node) bool {
	if n == nil {
		return false
	}
	targetID := n.GetID()
	for _, node := range vn {
		if node == nil {
			continue
		}
		if node == n || (targetID != nil && node.GetID() == targetID) {
			return true
		}
	}
	return false
}

type Edge struct {
	source          *Node
	destination     *Node
	value           float64
	properties      map[string]interface{}
	traversable     bool
	traversableFunc *TraversableEdgeFunction
	nodeValueFunc   *EdgeNodeValueFunction
}

func (e *Edge) IsTraversable() bool {
	if !e.traversable || e.destination == nil || !e.destination.IsTraversable() {
		return false
	}
	if e.traversableFunc != nil && *e.traversableFunc != nil {
		return (*e.traversableFunc)(e)
	}
	return true
}

func (e *Edge) SetTraversable(b bool) *Edge {
	e.traversable = b
	return e
}

func (e *Edge) GetSource() *Node {
	return e.source
}

func (e *Edge) GetDestination() *Node {
	return e.destination
}

func (e *Edge) SetDestination(o *Node) *Edge {
	e.destination = o
	return e
}

func (e *Edge) GetValue() float64 {
	return e.value
}

func (e *Edge) GetNodeValue(nv NodeValue) float64 {
	if e.nodeValueFunc != nil && *e.nodeValueFunc != nil {
		return (*e.nodeValueFunc)(e, nv)
	}
	return e.GetValue()
}

func (e *Edge) SetNodeValueFunction(nvf *EdgeNodeValueFunction) *Edge {
	e.nodeValueFunc = nvf
	return e
}

func (e *Edge) AddProperty(id string, value interface{}) *Edge {
	if e.properties == nil {
		e.properties = make(map[string]interface{})
	}
	e.properties[id] = value
	return e
}

func (e *Edge) GetProperty(id string) interface{} {
	if v, ok := e.properties[id]; ok {
		return v
	}
	return nil
}

type Node struct {
	id              interface{}
	edges           []*Edge
	properties      map[string]interface{}
	traversable     bool
	traversableFunc *TraversableNodeFunction
}

func (n Node) String() string {
	return fmt.Sprintf("%v, %v", n.id, n.properties)
}

func (n *Node) GetID() interface{} {
	return n.id
}

func (n *Node) GetEdges() []*Edge {
	edges := make([]*Edge, len(n.edges), len(n.edges))
	for i := range n.edges {
		edges[i] = n.edges[i]
	}
	return edges
}

func (n *Node) GetTraversableEdges() []*Edge {
	edges := make([]*Edge, 0, len(n.edges))
	for i := range n.edges {
		if n.edges[i].IsTraversable() {
			edges = append(edges, n.edges[i])
		}
	}
	return edges
}

func (n *Node) IsTraversable() bool {
	if !n.traversable {
		return false
	}
	if n.traversableFunc != nil && *n.traversableFunc != nil {
		return (*n.traversableFunc)(n)
	}
	return true
}

func (n *Node) SetTraversable(b bool) *Node {
	n.traversable = b
	return n
}

func (n *Node) SetTraversableFunction(f TraversableNodeFunction) *Node {
	fn := f
	n.traversableFunc = &fn
	return n
}

func (n *Node) AddProperty(id string, value interface{}) *Node {
	if n.properties == nil {
		n.properties = make(map[string]interface{})
	}
	n.properties[id] = value
	return n
}

func (n *Node) GetProperty(id string) interface{} {
	if v, ok := n.properties[id]; ok {
		return v
	}
	return nil
}

func (n *Node) AddEdge(o *Node, w float64) *Edge {
	e := Edge{source: n, destination: o, value: w, traversable: true}
	e.properties = make(map[string]interface{})
	if n.edges == nil {
		n.edges = make([]*Edge, 0, 8)
	}
	n.edges = append(n.edges, &e)
	return &e
}

type Graph struct {
	nodes map[interface{}]*Node
}

func NewGraph() *Graph {
	g := new(Graph)
	g.nodes = make(map[interface{}]*Node)
	return g
}

func (g *Graph) Len() int {
	return len(g.nodes)
}

func (g *Graph) CreateNode(id interface{}) *Node {
	if existing, ok := g.nodes[id]; ok {
		return existing
	}
	n := new(Node)
	n.id = id
	n.properties = make(map[string]interface{})
	n.traversable = true
	g.nodes[n.id] = n
	return n
}

func (g *Graph) GetNode(id interface{}) *Node {
	if n, ok := g.nodes[id]; ok {
		return n
	}
	return nil
}

func (g *Graph) GetNodes() []*Node {
	ns := make([]*Node, len(g.nodes), len(g.nodes))
	i := 0
	for _, n := range g.nodes {
		ns[i] = n
		i++
	}
	return ns
}

func (g *Graph) GetTraversableNodes() []*Node {
	ns := make([]*Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		if n.IsTraversable() {
			ns = append(ns, n)
		}
	}
	return ns
}

func (g *Graph) GetNonTraversableNodes() []*Node {
	ns := make([]*Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		if !n.IsTraversable() {
			ns = append(ns, n)
		}
	}
	return ns
}

func (g *Graph) Merge(og *Graph) {
	for id, n := range og.nodes {
		g.nodes[id] = n
	}
}

func (g *Graph) GetNodeCount() int {
	return len(g.nodes)
}

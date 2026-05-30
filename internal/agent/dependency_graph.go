// Package agent provides dependency graph for task scheduling.
//
// DependencyGraph represents a directed acyclic graph (DAG) of task dependencies.
// It supports:
// - Adding nodes (tasks)
// - Adding edges (dependencies)
// - Detecting cycles
// - Topological sorting
package agent

import (
	"fmt"
)

// DependencyGraph represents a directed acyclic graph of task dependencies.
type DependencyGraph struct {
	nodes map[string]bool
	edges map[string][]string // node -> list of nodes it depends on
}

// NewDependencyGraph creates a new empty dependency graph.
func NewDependencyGraph() *DependencyGraph {
	return &DependencyGraph{
		nodes: make(map[string]bool),
		edges: make(map[string][]string),
	}
}

// AddNode adds a node (task) to the graph.
func (g *DependencyGraph) AddNode(id string) {
	g.nodes[id] = true
}

// AddEdge adds a dependency edge: from depends on to.
func (g *DependencyGraph) AddEdge(from, to string) error {
	if !g.nodes[from] {
		return fmt.Errorf("node %s not found", from)
	}
	if !g.nodes[to] {
		return fmt.Errorf("node %s not found", to)
	}

	// Check for self-dependency
	if from == to {
		return fmt.Errorf("self-dependency detected: %s", from)
	}

	// Check if edge already exists
	for _, dep := range g.edges[from] {
		if dep == to {
			return nil // Already exists
		}
	}

	g.edges[from] = append(g.edges[from], to)
	return nil
}

// GetDependencies returns the list of nodes that the given node depends on.
func (g *DependencyGraph) GetDependencies(id string) []string {
	return g.edges[id]
}

// GetDependents returns the list of nodes that depend on the given node.
func (g *DependencyGraph) GetDependents(id string) []string {
	var dependents []string
	for node, deps := range g.edges {
		for _, dep := range deps {
			if dep == id {
				dependents = append(dependents, node)
			}
		}
	}
	return dependents
}

// HasCycle detects if the graph has a cycle.
func (g *DependencyGraph) HasCycle() bool {
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	for node := range g.nodes {
		if !visited[node] {
			if g.hasCycleDFS(node, visited, recStack) {
				return true
			}
		}
	}
	return false
}

// hasCycleDFS is the recursive DFS helper for cycle detection.
func (g *DependencyGraph) hasCycleDFS(node string, visited, recStack map[string]bool) bool {
	visited[node] = true
	recStack[node] = true

	for _, dep := range g.edges[node] {
		if !visited[dep] {
			if g.hasCycleDFS(dep, visited, recStack) {
				return true
			}
		} else if recStack[dep] {
			return true
		}
	}

	recStack[node] = false
	return false
}

// TopologicalSort returns a topological ordering of the nodes.
// Nodes with no dependencies come first.
// Returns error if the graph has a cycle.
func (g *DependencyGraph) TopologicalSort() ([]string, error) {
	if g.HasCycle() {
		return nil, fmt.Errorf("graph has a cycle")
	}

	// Calculate in-degree for each node
	// inDegree[node] = number of nodes that this node depends on
	inDegree := make(map[string]int)
	for node := range g.nodes {
		inDegree[node] = len(g.edges[node])
	}

	// Find nodes with no dependencies
	var queue []string
	for node, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, node)
		}
	}

	var result []string
	for len(queue) > 0 {
		// Dequeue
		node := queue[0]
		queue = queue[1:]
		result = append(result, node)

		// Find nodes that depend on this node
		for otherNode, deps := range g.edges {
			for _, dep := range deps {
				if dep == node {
					inDegree[otherNode]--
					if inDegree[otherNode] == 0 {
						queue = append(queue, otherNode)
					}
				}
			}
		}
	}

	// Check if all nodes were processed
	if len(result) != len(g.nodes) {
		return nil, fmt.Errorf("graph has a cycle (processed %d of %d nodes)", len(result), len(g.nodes))
	}

	return result, nil
}

// GetExecutionBatches returns batches of nodes that can be executed in parallel.
// Nodes in the same batch have no dependencies on each other.
func (g *DependencyGraph) GetExecutionBatches() ([][]string, error) {
	sorted, err := g.TopologicalSort()
	if err != nil {
		return nil, err
	}

	// Calculate in-degree for each node
	inDegree := make(map[string]int)
	for node := range g.nodes {
		inDegree[node] = 0
	}
	for _, deps := range g.edges {
		for _, dep := range deps {
			inDegree[dep]++
		}
	}

	// Group nodes by their in-degree (level in the DAG)
	batches := make([][]string, 0)
	processed := make(map[string]bool)

	for len(processed) < len(sorted) {
		var batch []string
		for _, node := range sorted {
			if processed[node] {
				continue
			}

			// Check if all dependencies are processed
			allDepsProcessed := true
			for _, dep := range g.edges[node] {
				if !processed[dep] {
					allDepsProcessed = false
					break
				}
			}

			if allDepsProcessed {
				batch = append(batch, node)
			}
		}

		if len(batch) == 0 {
			// Should not happen if graph is acyclic
			break
		}

		// Mark batch as processed
		for _, node := range batch {
			processed[node] = true
		}
		batches = append(batches, batch)
	}

	return batches, nil
}

// NodeCount returns the number of nodes in the graph.
func (g *DependencyGraph) NodeCount() int {
	return len(g.nodes)
}

// EdgeCount returns the number of edges in the graph.
func (g *DependencyGraph) EdgeCount() int {
	count := 0
	for _, deps := range g.edges {
		count += len(deps)
	}
	return count
}

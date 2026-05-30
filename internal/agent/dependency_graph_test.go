package agent

import (
	"testing"
)

func TestNewDependencyGraph(t *testing.T) {
	g := NewDependencyGraph()
	if g == nil {
		t.Fatal("expected non-nil graph")
	}
	if g.NodeCount() != 0 {
		t.Errorf("expected 0 nodes, got %d", g.NodeCount())
	}
}

func TestAddNode(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")

	if g.NodeCount() != 2 {
		t.Errorf("expected 2 nodes, got %d", g.NodeCount())
	}
}

func TestAddEdge(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")

	err := g.AddEdge("B", "A") // B depends on A
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	deps := g.GetDependencies("B")
	if len(deps) != 1 || deps[0] != "A" {
		t.Errorf("expected B to depend on A, got %v", deps)
	}
}

func TestAddEdge_SelfDependency(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")

	err := g.AddEdge("A", "A")
	if err == nil {
		t.Error("expected error for self-dependency")
	}
}

func TestAddEdge_MissingNode(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")

	err := g.AddEdge("A", "B")
	if err == nil {
		t.Error("expected error for missing node")
	}
}

func TestGetDependents(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("B", "A") // B depends on A
	g.AddEdge("C", "A") // C depends on A

	dependents := g.GetDependents("A")
	if len(dependents) != 2 {
		t.Errorf("expected 2 dependents for A, got %d", len(dependents))
	}
}

func TestHasCycle_NoCycle(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("B", "A") // B depends on A
	g.AddEdge("C", "B") // C depends on B

	if g.HasCycle() {
		t.Error("expected no cycle")
	}
}

func TestHasCycle_WithCycle(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("B", "A") // B depends on A
	g.AddEdge("C", "B") // C depends on B
	g.AddEdge("A", "C") // A depends on C -> cycle!

	if !g.HasCycle() {
		t.Error("expected cycle detected")
	}
}

func TestTopologicalSort_Linear(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("B", "A") // B depends on A
	g.AddEdge("C", "B") // C depends on B

	sorted, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// A should come before B, B should come before C
	indexA := findIndex(sorted, "A")
	indexB := findIndex(sorted, "B")
	indexC := findIndex(sorted, "C")

	// Note: Topological sort returns nodes in reverse dependency order
	// So A (no deps) comes first, then B (depends on A), then C (depends on B)
	if indexA >= indexB || indexB >= indexC {
		t.Errorf("unexpected order: %v", sorted)
	}
}

func TestTopologicalSort_Parallel(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("C", "A") // C depends on A
	g.AddEdge("C", "B") // C depends on B

	sorted, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// A and B should come before C
	indexA := findIndex(sorted, "A")
	indexB := findIndex(sorted, "B")
	indexC := findIndex(sorted, "C")

	if indexA >= indexC || indexB >= indexC {
		t.Errorf("unexpected order: %v", sorted)
	}
}

func TestTopologicalSort_WithCycle(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")

	g.AddEdge("B", "A") // B depends on A
	g.AddEdge("A", "B") // A depends on B -> cycle!

	_, err := g.TopologicalSort()
	if err == nil {
		t.Error("expected error for cycle")
	}
}

func TestGetExecutionBatches_Linear(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("B", "A") // B depends on A
	g.AddEdge("C", "B") // C depends on B

	batches, err := g.GetExecutionBatches()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should be 3 batches: [A], [B], [C]
	if len(batches) != 3 {
		t.Errorf("expected 3 batches, got %d: %v", len(batches), batches)
	}
}

func TestGetExecutionBatches_Parallel(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("C", "A") // C depends on A
	g.AddEdge("C", "B") // C depends on B

	batches, err := g.GetExecutionBatches()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should be 2 batches: [A, B], [C]
	if len(batches) != 2 {
		t.Errorf("expected 2 batches, got %d: %v", len(batches), batches)
	}
	if len(batches[0]) != 2 {
		t.Errorf("expected first batch to have 2 items, got %d", len(batches[0]))
	}
}

func TestEdgeCount(t *testing.T) {
	g := NewDependencyGraph()
	g.AddNode("A")
	g.AddNode("B")
	g.AddNode("C")

	g.AddEdge("B", "A")
	g.AddEdge("C", "B")
	g.AddEdge("C", "A")

	if g.EdgeCount() != 3 {
		t.Errorf("expected 3 edges, got %d", g.EdgeCount())
	}
}

func findIndex(slice []string, item string) int {
	for i, v := range slice {
		if v == item {
			return i
		}
	}
	return -1
}

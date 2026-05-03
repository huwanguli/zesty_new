package runner

import "testing"

func TestFindCycle_NoCycle(t *testing.T) {
	graph := map[string][]string{
		"a": {},
		"b": {"a"},
		"c": {"b"},
	}

	cycle := findCycle(graph)
	if len(cycle) != 0 {
		t.Fatalf("expect no cycle, got %v", cycle)
	}
}

func TestFindCycle_HasCycle(t *testing.T) {
	graph := map[string][]string{
		"a": {"c"},
		"b": {"a"},
		"c": {"b"},
	}

	cycle := findCycle(graph)
	if len(cycle) == 0 {
		t.Fatalf("expect cycle, got none")
	}

	// 至少应是闭环：首尾相等
	if cycle[0] != cycle[len(cycle)-1] {
		t.Fatalf("expect closed cycle path, got %v", cycle)
	}
}

func TestMergeVars_NoMutation(t *testing.T) {
	base := map[string]interface{}{"a": 1}
	overlay := map[string]interface{}{"b": 2}

	out := mergeVars(base, overlay)
	out["a"] = 999

	if base["a"] != 1 {
		t.Fatalf("base map mutated")
	}
}

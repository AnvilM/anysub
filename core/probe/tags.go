package probe

import (
	"slices"

	"anysub/core/model"
)

// Tags returns the tags to test in dependency order: every tag comes after all
// tags it depends on; ties and the members of a cycle keep config order.
func Tags(target model.Target, config []byte) ([]string, error) {
	g, err := load(target, config)
	if err != nil {
		return nil, err
	}
	return g.tested(g.order()), nil
}

// ConfigOrder returns the tags to test in config order: the outbounds, then the
// balancers.
func ConfigOrder(target model.Target, config []byte) ([]string, error) {
	g, err := load(target, config)
	if err != nil {
		return nil, err
	}
	all := make([]int, len(g.entries))
	for i := range all {
		all[i] = i
	}
	return g.tested(all), nil
}

// tested returns the names of the listed entries that are tested.
func (g *graph) tested(entries []int) []string {
	var tags []string
	for _, i := range entries {
		if g.entries[i].kind != endpoint {
			tags = append(tags, g.entries[i].name)
		}
	}
	return tags
}

// dependencies returns everything an entry depends on.
func (g *graph) dependencies(i int) []int {
	return slices.Concat(g.detours[i], g.members[i])
}

// order sorts the entries by dependency. The cycles of the graph are found
// first; each is then placed as a whole, the earliest ready one first.
func (g *graph) order() []int {
	cycles := g.cycles()
	cycleOf := make([]int, len(g.entries))
	for c, cycle := range cycles {
		for _, i := range cycle {
			cycleOf[i] = c
		}
	}
	placed := make([]bool, len(cycles))
	ready := func(c int) bool {
		for _, i := range cycles[c] {
			for _, j := range g.dependencies(i) {
				if d := cycleOf[j]; d != c && !placed[d] {
					return false
				}
			}
		}
		return true
	}

	order := make([]int, 0, len(g.entries))
	for range cycles {
		next := -1
		for c := range cycles {
			// Cycles are sorted members; the first member gives the position.
			if !placed[c] && (next < 0 || cycles[c][0] < cycles[next][0]) && ready(c) {
				next = c
			}
		}
		placed[next] = true
		order = append(order, cycles[next]...)
	}
	return order
}

// cycles splits the entries into strongly connected components (Tarjan), each
// in config order. An entry outside every cycle is a component of its own.
func (g *graph) cycles() [][]int {
	var (
		result  [][]int
		stack   []int
		counter int
		number  = make([]int, len(g.entries)) // 0 = not visited
		low     = make([]int, len(g.entries))
		onStack = make([]bool, len(g.entries))
		visit   func(int)
	)
	visit = func(i int) {
		counter++
		number[i], low[i] = counter, counter
		stack = append(stack, i)
		onStack[i] = true
		for _, j := range g.dependencies(i) {
			switch {
			case number[j] == 0:
				visit(j)
				low[i] = min(low[i], low[j])
			case onStack[j]:
				low[i] = min(low[i], number[j])
			}
		}
		if low[i] != number[i] {
			return
		}
		at := slices.Index(stack, i)
		component := slices.Clone(stack[at:])
		stack = stack[:at]
		for _, j := range component {
			onStack[j] = false
		}
		slices.Sort(component)
		result = append(result, component)
	}
	for i := range g.entries {
		if number[i] == 0 {
			visit(i)
		}
	}
	return result
}

package stats

import "sort"

// Holm returns Holm step down adjusted p values in the original order.
// Holm controls the family wise error rate and is uniformly more powerful
// than plain Bonferroni, so it is the default guard for secondary metrics.
func Holm(pvals []float64) []float64 {
	m := len(pvals)
	out := make([]float64, m)
	order := sortedOrder(pvals)
	running := 0.0
	for rank, idx := range order {
		adj := float64(m-rank) * pvals[idx]
		if adj > running {
			running = adj
		}
		out[idx] = minF(1, running)
	}
	return out
}

// BenjaminiHochberg returns false discovery rate adjusted p values
// (q values) in the original order.
func BenjaminiHochberg(pvals []float64) []float64 {
	m := len(pvals)
	out := make([]float64, m)
	order := sortedOrder(pvals)
	running := 1.0
	for i := m - 1; i >= 0; i-- {
		idx := order[i]
		adj := float64(m) / float64(i+1) * pvals[idx]
		if adj < running {
			running = adj
		}
		out[idx] = minF(1, running)
	}
	return out
}

func sortedOrder(pvals []float64) []int {
	order := make([]int, len(pvals))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return pvals[order[a]] < pvals[order[b]]
	})
	return order
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

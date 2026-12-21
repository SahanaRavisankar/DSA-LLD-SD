type LittlesLawCalculator struct {
}

func Constructor() LittlesLawCalculator {
	return LittlesLawCalculator{}
}

func (this *LittlesLawCalculator) Solve(
	throughput float64,
	concurrency float64,
	latencySeconds float64,
) float64 {
	if concurrency == -1 {
		return math.Round(latencySeconds * throughput * 100000.0) / 100000.0
	} else if throughput == -1 {
		return math.Round((concurrency / latencySeconds) * 100000.0) / 100000.0
	} else {
		return math.Round((concurrency / throughput) * 100000.0) / 100000.0
	}
}

/**
 * Your LittlesLawCalculator object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Solve(throughput, concurrency, latencySeconds);
 */
type AmdahlSpeedupCalculator struct {
}

func Constructor() AmdahlSpeedupCalculator {
	return AmdahlSpeedupCalculator{}
}

func (this *AmdahlSpeedupCalculator) Speedup(parallelFraction float64, processors int) float64 {
	newRuntime := (1 - parallelFraction) + parallelFraction / float64(processors)
	return 1 / newRuntime
}

/**
 * Your AmdahlSpeedupCalculator object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Speedup(parallelFraction, processors);
 */
type AvailabilityCalculator struct {
}

func Constructor() AvailabilityCalculator {
	return AvailabilityCalculator{}

}

func (this *AvailabilityCalculator) Calculate(uptimes []float64, mode string) float64 {
	res := 1.0
	if mode == "series" {
		for _, uptime := range uptimes {
			res *= uptime
		}
	} else {
		for _, uptime := range uptimes {
			res *= (1 - uptime)
		}
		res = 1 - res
	}
	return math.Round(res * 10000.0) / 10000.0
}

/**
 * Your AvailabilityCalculator object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Calculate(uptimes, mode);
 */
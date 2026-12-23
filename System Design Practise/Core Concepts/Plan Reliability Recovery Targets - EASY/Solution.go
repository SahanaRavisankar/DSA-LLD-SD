type ReliabilityRecoveryPlanner struct {
}

func Constructor() ReliabilityRecoveryPlanner {
	return ReliabilityRecoveryPlanner{}
}

func (this *ReliabilityRecoveryPlanner) Availability(mtbf float64, mttr float64) float64 {
	return math.Round(100000.0 * (mtbf/(mtbf + mttr)))/100000.0
}

func (this *ReliabilityRecoveryPlanner) MaximumMttr(mtbf float64, target float64) float64 {
	return math.Round((mtbf * (1-target)/target) * 100000.0)/100000.0
}

func (this *ReliabilityRecoveryPlanner) MeetsTarget(
	mtbf float64,
	mttr float64,
	target float64,
) bool {
	return this.Availability(mtbf, mttr) >= target
}

/**
 * Your ReliabilityRecoveryPlanner object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Availability(mtbfHours, mttrHours);
 * param_2 := obj.MaximumMttr(mtbfHours, targetAvailability);
 * param_3 := obj.MeetsTarget(mtbfHours, mttrHours, targetAvailability);
 */
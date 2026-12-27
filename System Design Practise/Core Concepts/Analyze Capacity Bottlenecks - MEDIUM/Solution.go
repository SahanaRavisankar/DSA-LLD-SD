type CapacityBottleneckAnalyzer struct {
}

func Constructor() CapacityBottleneckAnalyzer {
	return CapacityBottleneckAnalyzer{}
}

func (this *CapacityBottleneckAnalyzer) MaxThroughput(
	nums []float64,
	wpr []float64,
) float64 {
    mini := nums[0]/wpr[0]
	for i := range len(nums) {
		mini = math.Min(mini, nums[i]/wpr[i])
	}
	return mini
}

func (this *CapacityBottleneckAnalyzer) Bottleneck(
	comps []string,
	nums []float64,
	wpr []float64,
) string {
    res := comps[0]
	mini := nums[0]/wpr[0]
	for i := range len(nums) {
		if mini > nums[i]/wpr[i] {
			res = comps[i]
			mini = nums[i]/wpr[i]
		} else if mini == nums[i]/wpr[i] {
			res = min(res, comps[i])
		}
	}
	return res
}

/**
 * Your CapacityBottleneckAnalyzer object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.MaxThroughput(capacities, workPerRequest);
 * param_2 := obj.Bottleneck(components, capacities, workPerRequest);
 */
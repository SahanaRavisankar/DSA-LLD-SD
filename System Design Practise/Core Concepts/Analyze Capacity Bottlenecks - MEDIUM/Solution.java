class CapacityBottleneckAnalyzer {
    public CapacityBottleneckAnalyzer() {}

    public double maxThroughput(double[] nums, double[] wpr) {
        double min = nums[0]/wpr[0];
        for (int i = 0; i < nums.length; i++) {
            min = Math.min(min, nums[i]/wpr[i]);
        }
        return min;
    }

    public String bottleneck(String[] comps, double[] nums, double[] wpr) {
        String res = comps[0];
        double max = nums[0]/wpr[0];
        for (int i=0; i<nums.length; i++) {
            if (max > nums[i]/wpr[i]) {
                max = nums[i]/wpr[i];
                res = comps[i];
            } else if (max == nums[i]/wpr[i]) {
                res = res.compareTo(comps[i]) < 0 ? res : comps[i];
            }
        }
        return res;
    }
}

/**
 * Your CapacityBottleneckAnalyzer object will be instantiated and called as such:
 * CapacityBottleneckAnalyzer obj = new CapacityBottleneckAnalyzer();
 * double param_1 = obj.maxThroughput(capacities, workPerRequest);
 * String param_2 = obj.bottleneck(components, capacities, workPerRequest);
 */
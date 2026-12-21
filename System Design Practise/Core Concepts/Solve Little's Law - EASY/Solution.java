class LittlesLawCalculator {
    public LittlesLawCalculator() {}

    public double solve(double throughput, double concurrency, double latencySeconds) {
        if (concurrency == -1) {
            return Math.round(throughput * latencySeconds * 100000.0) / 100000.0;
        } else if (latencySeconds == -1) {
            return Math.round((concurrency / throughput) * 100000.0) / 100000.0;
        } else {
            return Math.round((concurrency / latencySeconds) * 100000.0) / 100000.0;
        }
    }
}

/**
 * Your LittlesLawCalculator object will be instantiated and called as such:
 * LittlesLawCalculator obj = new LittlesLawCalculator();
 * double param_1 = obj.solve(throughput, concurrency, latencySeconds);
 */
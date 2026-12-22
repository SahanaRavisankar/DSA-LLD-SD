class AmdahlSpeedupCalculator {
    public AmdahlSpeedupCalculator() {}

    public double speedup(double parallelFraction, int processors) {
        double runtime = (1 - parallelFraction) + parallelFraction / (double) processors;
        return 1 / runtime;
    }
}

/**
 * Your AmdahlSpeedupCalculator object will be instantiated and called as such:
 * AmdahlSpeedupCalculator obj = new AmdahlSpeedupCalculator();
 * double param_1 = obj.speedup(parallelFraction, processors);
 */
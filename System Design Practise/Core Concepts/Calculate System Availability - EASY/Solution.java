class AvailabilityCalculator {
    public AvailabilityCalculator() {}

    public double calculate(double[] uptimes, String mode) {
        double res = 1.0;
        if (mode.equals("series")) {
            for (double uptime : uptimes) {
                res *= uptime;
            }
        } else {
            for (double uptime : uptimes) {
                res *= (1 - uptime);
            }
            res = 1 - res;
        }

        return Math.round(res * 10000.0) / 10000.0;
    }
}

/**
 * Your AvailabilityCalculator object will be instantiated and called as such:
 * AvailabilityCalculator obj = new AvailabilityCalculator();
 * double param_1 = obj.calculate(uptimes, mode);
 */
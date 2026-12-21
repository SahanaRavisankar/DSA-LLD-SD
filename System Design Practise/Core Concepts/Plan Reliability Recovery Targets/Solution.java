class ReliabilityRecoveryPlanner {
    public ReliabilityRecoveryPlanner() {}

    public double availability(double mtbf, double mttr) {
        return Math.round((mtbf / (mtbf + mttr)) * 100000.0)/100000.0;
    }

    public double maximumMttr(double mtbf, double target) {
        return Math.round(((mtbf * (1-target))/target) * 100000.0)/100000.0;
    }

    public boolean meetsTarget(double mtbf, double mttr, double target) {
        return availability(mtbf, mttr) >= target;
    }
}

/**
 * Your ReliabilityRecoveryPlanner object will be instantiated and called as such:
 * ReliabilityRecoveryPlanner obj = new ReliabilityRecoveryPlanner();
 * double param_1 = obj.availability(mtbfHours, mttrHours);
 * double param_2 = obj.maximumMttr(mtbfHours, targetAvailability);
 * boolean param_3 = obj.meetsTarget(mtbfHours, mttrHours, targetAvailability);
 */
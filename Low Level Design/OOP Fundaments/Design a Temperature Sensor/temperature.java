class TemperatureSensor {
    // Add private storage for accepted readings.
    // getReadings must return a copy, not this internal collection.

    List<Integer> list;
    private int sum;
    public TemperatureSensor() {
        list = new ArrayList<>();
        sum = 0;
    }

    public boolean addReading(int value) {
        if (value >= -50 && value <= 150) {
            list.add(value);
            sum += value;
            return true;
        }
        return false;
    }

    public int getReadingCount() {
        return list.size();
    }

    public double getAverage() {
        return (double) sum / getReadingCount();
    }

    public int[] getReadings() {
        return list.stream().mapToInt(Integer::intValue).toArray();
    }
}

/**
 * Your TemperatureSensor object will be instantiated and called as such:
 * TemperatureSensor obj = new TemperatureSensor();
 * boolean param_1 = obj.addReading(value);
 * int param_2 = obj.getReadingCount();
 * double param_3 = obj.getAverage();
 * int[] param_4 = obj.getReadings();
 */
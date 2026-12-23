type TemperatureSensor struct {
	// Add an unexported field for accepted readings.
	list []int
	sum int
}

func Constructor() TemperatureSensor {
	return TemperatureSensor {
		list: []int{},
		sum: 0,
	}
}

func (sensor *TemperatureSensor) AddReading(value int) bool {
	if value >= -50 && value <= 150 {
		sensor.sum += value
		sensor.list = append(sensor.list, value)
		return true
	}
	return false
}

func (sensor *TemperatureSensor) GetReadingCount() int {
	return len(sensor.list)
}

func (sensor *TemperatureSensor) GetAverage() float64 {
	return float64(sensor.sum)/float64(sensor.GetReadingCount())
}

func (sensor *TemperatureSensor) GetReadings() []int {
	return slices.Clone(sensor.list)
}

/**
 * Your TemperatureSensor object will be instantiated and called as such:
 * obj := Constructor()
 * param_1 := obj.AddReading(value)
 * param_2 := obj.GetReadingCount()
 * param_3 := obj.GetAverage()
 * param_4 := obj.GetReadings()
 */
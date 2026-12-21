// Implement struct Car

type Car struct {
	brand string
	model string
    speed int
}

func Constructor(brand string, model string) Car {
    return Car{
		brand: brand,
		model: model,
		speed: 0,
	}
}

func (this *Car) Accelerate(amount int) int {
    this.speed += amount
	return this.speed
}

func (this *Car) Brake(amount int) int {
    this.speed -= amount
	if this.speed < 0 {
		this.speed = 0
	}
	return this.speed
}

func (this *Car) GetSpeed() int {
    return this.speed
}

func (this *Car) Describe() string {
    return fmt.Sprintf("%s %s at %d km/h", this.brand, this.model, this.speed)
}

/**
 * Your Car object will be instantiated and called as such:
 * obj := Constructor(brand, model);
 * param_1 := obj.Accelerate(amount);
 * param_2 := obj.Brake(amount);
 * param_3 := obj.GetSpeed();
 * param_4 := obj.Describe();
 */
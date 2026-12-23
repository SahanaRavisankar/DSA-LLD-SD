// Define a Shape interface with Area(), Perimeter(), and Name().
// Implement the shared description formatting once in describeShape.
//
// Implement Circle and Rectangle as Shape types.
// ShapeCalculator is provided. Do not modify it.

type Shape interface {
	Area() float64
	Perimeter() float64
	Name() string
}

func describeShape(s Shape) string {
	return fmt.Sprintf("Shape: %s, Area: %.02f, Perimeter: %.02f", s.Name(), s.Area(), s.Perimeter())
}

type Circle struct {
	radius float64
}

type Rectangle struct {
	width float64
	height float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
}

func (c Circle) Name() string {
	return "Circle"
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.height + r.width)
}

func (r Rectangle) Name() string {
	return "Rectangle"
}

type ShapeCalculator struct {
	shapes []Shape
}

func Constructor() ShapeCalculator {
	return ShapeCalculator{shapes: []Shape{}}
}

func (calculator *ShapeCalculator) AddCircle(radius float64) int {
	calculator.shapes = append(calculator.shapes, Circle{radius: radius})
	return len(calculator.shapes) - 1
}

func (calculator *ShapeCalculator) AddRectangle(width float64, height float64) int {
	calculator.shapes = append(calculator.shapes, Rectangle{width: width, height: height})
	return len(calculator.shapes) - 1
}

func (calculator *ShapeCalculator) Area(index int) float64 {
	return calculator.shapes[index].Area()
}

func (calculator *ShapeCalculator) Perimeter(index int) float64 {
	return calculator.shapes[index].Perimeter()
}

func (calculator *ShapeCalculator) Describe(index int) string {
	return describeShape(calculator.shapes[index])
}

func (calculator *ShapeCalculator) TotalArea() float64 {
	sum := 0.0
	for _, shape := range calculator.shapes {
		sum += shape.Area()
	}
	return sum
}

/**
 * Your ShapeCalculator object will be instantiated and called as such:
 * obj := Constructor()
 * param_1 := obj.AddCircle(radius)
 * param_2 := obj.AddRectangle(width, height)
 * param_3 := obj.Area(index)
 * param_4 := obj.Perimeter(index)
 * param_5 := obj.Describe(index)
 * param_6 := obj.TotalArea()
 */
// Implement Color above TrafficLight as a named integer type.
// Required constants: Red, Green, Yellow.
// Required methods:
// - Name() string
// - Duration() int
// - Next() Color
// TrafficLight is complete; do not modify it.
type Color int
const (
	Red Color = iota
	Green
	Yellow
)

var duration = map[Color]int {
	Red: 30,
	Green: 25,
	Yellow: 5,
}

var names = map[Color]string {
	Red: "RED",
	Green: "GREEN",
	Yellow: "YELLOW",
}

func (c Color) Name() string {
	return names[c]
}

func (c Color) Duration() int {
	return duration[c]
}

func (c Color) Next() Color {
	return (c + 1) % 3
}

type TrafficLight struct {
	current Color
}

func Constructor(startColor string) TrafficLight {
	switch strings.ToUpper(startColor) {
	case "GREEN":
		return TrafficLight{current: Green}
	case "YELLOW":
		return TrafficLight{current: Yellow}
	default:
		return TrafficLight{current: Red}
	}
}

func (this *TrafficLight) GetColor() string {
	return this.current.Name()
}

func (this *TrafficLight) GetDuration() int {
	return this.current.Duration()
}

func (this *TrafficLight) Next() string {
	this.current = this.current.Next()
	return this.current.Name()
}

func (this *TrafficLight) Describe() string {
	return fmt.Sprintf("%s (%ds)", this.current.Name(), this.current.Duration())
}
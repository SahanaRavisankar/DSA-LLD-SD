// Define an abstract Shape class that stores its name, declares area()
// and perimeter(), and implements describe() once for every shape.
//
// Implement Circle and Rectangle as concrete Shape subclasses.
// ShapeCalculator is provided. Do not modify it.

abstract class Shape {
    abstract double area();
    abstract double perimeter();
    abstract String describe();
}

class Circle extends Shape {
    double radius;
    Circle(double radius) {
        this.radius = radius;
    }

    @Override
    double area() {
        return Math.PI * radius * radius;
    }

    @Override
    double perimeter() {
        return 2 * Math.PI * radius;
    }

    @Override
    String describe() {
        return String.format("Shape: Circle, Area: %.02f, Perimeter: %.02f", this.area(), this.perimeter());
    }
}

class Rectangle extends Shape {
    double width;
    double height;
    Rectangle(double width, double height) {
        this.width = width;
        this.height = height;
    }

    @Override
    double area() {
        return width * height;
    }

    @Override
    double perimeter() {
        return 2 * (width + height);
    }

    @Override
    String describe() {
        return String.format("Shape: Rectangle, Area: %.02f, Perimeter: %.02f", this.area(), this.perimeter());
    }
}

class ShapeCalculator {
    private final List<Shape> shapes = new ArrayList<>();

    public ShapeCalculator() {
    }

    public int addCircle(double radius) {
        shapes.add(new Circle(radius));
        return shapes.size() - 1;
    }

    public int addRectangle(double width, double height) {
        shapes.add(new Rectangle(width, height));
        return shapes.size() - 1;
    }

    public double area(int index) {
        return shapes.get(index).area();
    }

    public double perimeter(int index) {
        return shapes.get(index).perimeter();
    }

    public String describe(int index) {
        return shapes.get(index).describe();
    }

    public double totalArea() {
        double sum = 0;
        for (Shape shape : shapes) {
            sum += shape.area();
        }
        return sum;
    }
}

/**
 * Your ShapeCalculator object will be instantiated and called as such:
 * ShapeCalculator obj = new ShapeCalculator();
 * int param_1 = obj.addCircle(radius);
 * int param_2 = obj.addRectangle(width, height);
 * double param_3 = obj.area(index);
 * double param_4 = obj.perimeter(index);
 * String param_5 = obj.describe(index);
 * double param_6 = obj.totalArea();
 */
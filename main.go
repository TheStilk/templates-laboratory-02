package main

import (
	"lab02/calc"
	"lab02/math"
	"lab02/order"
	"lab02/shapes"
	"lab02/vehicle"
)

func main() {
	os := &order.OrderService{}
	os.CreateOrder("Laptop", 1, 999.99)
	os.UpdateOrder("Laptop", 2, 999.88)

	car := vehicle.NewCar()
	truck := vehicle.NewTruck()
	car.Start()
	truck.Start()

	calc.Add(5, 3)

	circle := &shapes.Circle{Radius: 5.0}
	square := &shapes.Square{Side: 4.0}
	println("Circle area:", circle.Area())
	println("Square area:", square.Area())

	println("Add result:", math.Add(10, 20))
	println("Add and log result:", math.AddAndLog(1, 2))
}

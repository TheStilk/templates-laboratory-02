package vehicle

import "fmt"

type Vehicle struct {
	Name string
}

func (v *Vehicle) Start() {
	fmt.Printf("%s is starting\n", v.Name)
}

func (v *Vehicle) Stop() {
	fmt.Printf("%s is stopping\n", v.Name)
}

type Car struct {
	Vehicle
}

func NewCar() *Car {
	return &Car{Vehicle: Vehicle{Name: "Car"}}
}

type Truck struct {
	Vehicle
}

func NewTruck() *Truck {
	return &Truck{Vehicle: Vehicle{Name: "Truck"}}
}

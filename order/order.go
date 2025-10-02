package order

import "fmt"

func calculateTotal(quantity int, price float64) float64 {
	return float64(quantity) * price
}

type OrderService struct{}

func (os *OrderService) CreateOrder(productName string, quantity int, price float64) {
	total := calculateTotal(quantity, price)
	fmt.Printf("Order for %s created. Total: %.2f\n", productName, total)
}

func (os *OrderService) UpdateOrder(productName string, quantity int, price float64) {
	total := calculateTotal(quantity, price)
	fmt.Printf("Order for %s updated. New total: %.2f\n", productName, total)
}

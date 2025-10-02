package singleton

import "fmt"

type Service struct{}

func (s *Service) DoSomething() {
	fmt.Println("Doing something...")
}

var instance *Service

func GetInstance() *Service {
	if instance == nil {
		instance = &Service{}
	}
	return instance
}

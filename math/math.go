package math

func Add(a, b int) int {
	return a + b
}

func AddAndLog(a, b int) int {
	result := Add(a, b)
	println("Result:", result)
	return result
}

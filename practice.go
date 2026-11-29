package main

func Greet(name string) string {
	return "Hello, " + name + "!"
}

func Sum(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func IsEven(number int) bool {
	return number%2 == 0
}

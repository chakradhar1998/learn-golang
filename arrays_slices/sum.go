package main

func sum(numbers []int) int {
	add := 0
	for _, number := range numbers {
		add += number
	}
	return add
}

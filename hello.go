package main

import "fmt"

func main() {
	fmt.Println(Hello("Chris"))
}

func Hello(s string) string {
	return "Hello, " + s
}

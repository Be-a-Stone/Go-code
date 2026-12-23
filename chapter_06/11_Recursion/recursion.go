package main

import "fmt"

func sumTo(n int) int {
	if n < 2 {
		return 1
	}
	return n + sumTo(n-1)
}

func main() {
	a := sumTo(4)
	fmt.Println(a)
}

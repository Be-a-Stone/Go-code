package main

import "fmt"

func newAdder() func(int) int {
	sum := 0
	return func(i int) int {
		sum += i
		return sum
	}
}

func main() {
	sum1 := newAdder()
	fmt.Println(sum1(10))
	fmt.Println(sum1(20))
	fmt.Println(sum1(30))
	sum2 := newAdder()
	fmt.Println(sum2(1))
	fmt.Println(sum2(2))
	fmt.Println(sum2(3))
}

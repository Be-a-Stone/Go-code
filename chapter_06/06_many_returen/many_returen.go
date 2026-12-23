package main

import (
	"fmt"
)

func average(nums ...float64) float64 {
	if len(nums) == 0 {
		return 0
	}

	var sum float64
	for _, v := range nums {
		sum += v
	}

	end := sum / float64(len(nums))
	return end
}

func countPass(scores ...int) int {
	sum := 0
	for _, v := range scores {
		if v < 60 {
			sum++
		}
	}
	return sum
}

func main() {
	end := average(1, 2, 3, 4, 4)
	fmt.Println(end)
	sum := countPass(1, 2, 3, 4, 4)
	fmt.Print(sum)
}

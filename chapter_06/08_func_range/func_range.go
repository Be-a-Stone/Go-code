package main

import "fmt"

func addBonus(score int) int {
	score += 10
	return score
}

func main() {
	score := 80
	score = addBonus(score)
	fmt.Print(score)
}

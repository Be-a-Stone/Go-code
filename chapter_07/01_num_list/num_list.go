package main

import (
	"fmt"
)

func main() {
	numList := [...]int{23,34,23,12,34,23,56}
	fmt.Println(numList[0],numList[6])
	numList[0] = 0
	fmt.Println(numList)
}

package main

import "fmt"

func cookDinner(a int) {
	fmt.Println("开始做菜")
	defer fmt.Println("擦桌子")
	defer fmt.Println("洗锅")
	defer fmt.Println("关火")
	if a == 0 {
		fmt.Println("结束做菜")
		return
	}
}

func main() {
	cookDinner(0)
}

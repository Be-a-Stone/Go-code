package main

import "fmt"

func main() {
	s := "我爱Go,Go爱我"
	Go := 0
	where := 0
	times := []int{}
	for _, v := range s {
		where++
		if v == 'G' {
			Go++
			times = append(times, where)

		}
		fmt.Printf("%c", v)
	}
	fmt.Println()
	fmt.Print(Go)
	fmt.Print(times)
}

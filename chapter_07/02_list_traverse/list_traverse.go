package main

import "fmt"

func main() {
	scorce := [5]int{45, 67, 78, 34, 90}
	sum := 0
	min := scorce[0]
	ok := 0
	for _, v := range scorce {
		sum += v

		switch {
		case v < min:
			min = v
		case v >= 60:
			ok++
		}
	}
	fmt.Printf("平均分是：%.1f\n", float64(sum/len(scorce)))
	fmt.Println("最小值是：", min)
	fmt.Println("及格的人有：", ok)
}

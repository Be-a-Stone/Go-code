package main

import (
	"fmt"
)

func main() {
	scorce := []int{} //用切片接住分数
	end := ""
	sum := 0
	for i := 0; i < 6; i++ {
		//正常情况的输入分数
		fmt.Printf("请%s输入第%d位评委的打分: ", end, i+1)
		//接收输入的分数
		var answer int
		fmt.Scan(&answer)
		//进行判断
		switch {
		case answer < 100 && answer > 0: //正常的情况进行判断
			scorce = append(scorce, answer)
			end = ""
			sum += answer
		default: //失败的情况进行判断
			i--
			fmt.Println("分数无效，请重新输入")
			end = "重新"
		}
	}
	fmt.Printf("最后得分：%.2f", float32(sum/4))
}

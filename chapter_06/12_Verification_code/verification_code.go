package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// 获取验证码，填入n可以选择要生成几位验证码
func getCode(n int) string {
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := ""
	for range n {
		i := rand.IntN(len(chars))
		code += string(chars[i])
	}
	return code
}

// 用于把验证码中的小写字母都转换成大写的函数
func checkCode(input, code string) bool {
	return strings.EqualFold(input, code)
}

func main() {
	code := getCode(4)
	fmt.Println("验证码", code)
	fmt.Print("请输入：")

	var myCode string
	fmt.Scan(&myCode)
	end := checkCode(myCode, code)
	if end {
		fmt.Println("验证通过")
	} else {
		fmt.Println("验证失败")
	}
}

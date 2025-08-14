package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		// 使用bufio.NewReader创建一个I/O缓冲区用于高效读取输入,使用os.Stdin标准输入,
		// 使用bufio是常见处理标准输入/输出的选择
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		fmt.Println(input)
		// 清空input内容的空格,因为输入exit并回车时的input内容会包含\n
		clearInput := strings.TrimSpace(input)
		if clearInput == "quit" || clearInput == "exit" {
			os.Exit(2)
		}
	}
}

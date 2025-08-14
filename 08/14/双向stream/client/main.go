package main

import (
	"bufio"
	"context"
	"io"
	"log"
	"os"
	"strings"

	"learn/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	// defer cancel()

	conn, err := grpc.NewClient("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return
	}

	client := api.NewSayClient(conn)
	stream, err := client.SayHelloList23(context.Background())
	if err != nil {
		return
	}

	// 控制协程
	// make(chan any) 占位符,不占用内存,仅用于控制信号量
	waitc := make(chan any)
	// 读取服务器响应.因为服务器发送持续的流,所以需要持续的接收
	go func() {
		for {
			// 接收服务器发送的流
			res, err := stream.Recv()
			if err == io.EOF {
				close(waitc) // 读取服务器发送的流完毕之后关闭该协程
				return
			}
			if err != nil {
				log.Fatalf("接收错误: %v", err)
			}
			// 处理服务器的响应
			log.Printf("收到响应: %s", res.Msg)
		}
	}()

	// 创建带缓存IO区,用于高效读取输入
	reader := bufio.NewReader(os.Stdin)
	for {
		// 以换行符来分割读取到的内容
		input, err2 := reader.ReadString('\n')
		if err2 != nil {
			return
		}
		println("input" + input)
		// 如果不输入任何内容,则跳过本循环
		if len(input) == 0 {
			continue // 跳过本次循环,继续执行下一次循环
		}
		// 去除字符串开头和结尾的所有空白字符,用于判断用户的准确输入,例如exit
		clearInput := strings.TrimSpace(input)
		if clearInput == "exit" {
			break // 退出for循环,不在执行for
		}

		req := &api.Req{
			Name: input,
		}

		// 向服务器发送客户端流
		if err := stream.Send(req); err != nil {
			return
		}
	}

	// 关闭流
	if err := stream.CloseSend(); err != nil {
		return
	}
	// 等待所有响应接收完成
	<-waitc
}

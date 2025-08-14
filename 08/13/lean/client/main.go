package main

import (
	"context"
	"fmt"

	"lean/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 启动gRPC
	// var opts []grpc.DialOption
	conn, err := grpc.NewClient("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	// 关闭
	defer conn.Close()

	// 启动客户端
	client := api.NewSayClient(conn)
	ctx := context.Background()
	req := &api.Req{Name: "sss"}
	res, err := client.SayHello(ctx, req)
	if err != nil {
		return
	}
	fmt.Println(res)
}

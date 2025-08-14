package main

import (
	"context"
	"io"
	"log"
	"time"

	"learn/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {
	conn, err := grpc.NewClient("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	client := api.NewSayClient(conn)
	defer conn.Close()

	ReadStream(client)
	WriteStream(client)
}

func ReadStream(c api.SayClient) {
	// 超时控制
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()

	streamList, err := c.SayHelloList(ctx, &api.Req{Name: "111"})
	if err != nil {
		return
	}

	for {
		res, err := streamList.Recv()
		// 读取完毕就退出循环
		if err == io.EOF {
			break
		}
		// 读取到异常则抛出错误
		if err != nil {
			panic(err)
		}

		println(res.Msg)
	}
}

func WriteStream(c api.SayClient) {
	// ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	// defer cancel()

	// 客户端发送metadata
	// metadata.Pairs: 自动合并相同的key,把它们的值放到一个key里,value类型是[]string
	// header := metadata.Pairs("key1", "value2", "key2", "value2")
	// metadata.AppendToOutgoingContext: 向ctx原有的metadata的key进行追加,没有则创建
	md := metadata.Pairs("client-id", "12345", "auth-token", "bearer xyz")
	ctx := metadata.NewOutgoingContext(context.Background(), md)
	stream, err := c.SayHelloList2(ctx)
	if err != nil {
		log.Fatalf("1%v", err)
	}

	list := []string{"@", "!20", "!231"}
	for _, s := range list {
		err = stream.Send(&api.Req{Name: s})
		// stream.Header()
		if err != nil {
			log.Fatalf("2%v", err)
		}
	}
	recv, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("3%v", err)
	}
	println(recv.Msg)
}

package main

import (
	"io"
	"log"
	"net"

	"learn/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type say struct {
	api.UnimplementedSayServer
}

func main() {
	l, err := net.Listen("tcp", ":9091")
	if err != nil {
		panic(err)
	}

	s := grpc.NewServer([]grpc.ServerOption{}...)
	api.RegisterSayServer(s, &say{})

	s.Serve(l)
}

func (c *say) SayHelloList(req *api.Req, stream grpc.ServerStreamingServer[api.Res]) error {
	md, ok := metadata.FromIncomingContext(stream.Context())
	if ok {
		log.Printf("流开始时收到客户端 Metadata: %v", md)
	} else {
		println("md no:", md)
	}

	words := []string{
		"1",
		"@",
		"@3",
	}
	for _, word := range words {
		data := api.Res{Msg: word + req.Name}
		if err := stream.Send(&data); err != nil {
			return err
		}
	}
	return nil
}

func (c *say) SayHelloList2(stream api.Say_SayHelloList2Server) error {
	md, ok := metadata.FromIncomingContext(stream.Context())
	if ok {
		log.Printf("流开始时收到客户端 Metadata: %v", md)
	} else {
		println("md no:", md)
	}

	// 读取客户端发送过来的stream,应使用循环语句,因为客户端会持续发送
	var reply string
	for {
		// 读取客户端发送过来的流
		rev, err := stream.Recv()
		// 读取客户端发送过来的流完毕之后,返回响应
		if err == io.EOF {
			return stream.SendAndClose(&api.Res{Msg: reply})
		}
		// 读取异常则直接抛出错误
		if err != nil {
			log.Fatalf("4%v", err)
		}
		// 对客户端发送的流数据进行加工,处理等逻辑
		reply += "hello:" + rev.Name + " "
	}
}

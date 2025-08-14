package main

import (
	"context"
	"fmt"
	"net"

	"lean/api"

	"google.golang.org/grpc"
)

type say struct {
	api.UnimplementedSayServer
}

func (s *say) SayHello(ctx context.Context, in *api.Req) (*api.Res, error) {
	reply := in.Name
	return &api.Res{Reply: reply}, nil
}

func main() {
	// 启动TCP服务
	l, err := net.Listen("tcp", ":9091")
	if err != nil {
		panic(err)
	}

	// 创建gRPC实例
	var opts []grpc.ServerOption
	s := grpc.NewServer(opts...)

	// 注册服务
	api.RegisterSayServer(s, &say{})

	// 启动gRPC服务
	fmt.Println("start")
	s.Serve(l)
}

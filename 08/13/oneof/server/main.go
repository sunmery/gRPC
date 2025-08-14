package main

import (
	"context"
	"net"

	"learn/api"

	"google.golang.org/grpc"
)

type say struct {
	api.UnimplementedSayServer
}

func (c *say) SayHello(ctx context.Context, in *api.Req) (*api.Res, error) {
	switch in.Name {
	case "11":
		return &api.Res{Reply: &api.Res_Result{Result: &api.Result{
			Code: 200,
			Name: "hello" + in.Name,
		}}}, nil
	default:
		return &api.Res{Reply: &api.Res_Error{Error: &api.Error{
			Detil: "Error",
			Code:  400,
		}}}, nil
	}
}

func main() {
	l, err := net.Listen("tcp", ":9091")
	if err != nil {
		panic(err)
	}
	var opts []grpc.ServerOption
	server := grpc.NewServer(opts...)
	api.RegisterSayServer(server, &say{})
	err = server.Serve(l)
	if err != nil {
		panic(err)
	}
}

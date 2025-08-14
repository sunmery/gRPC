package main

import (
	"context"

	"learn/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client := api.NewSayClient(conn)
	res, err := client.SayHello(context.Background(), &api.Req{Name: "11"})
	if err != nil {
		return
	}
	switch v := res.Reply.(type) {
	case *api.Res_Result:
		Result(v)
	case *api.Res_Error:
		Error(v)
	}
}

func Result(in *api.Res_Result) {
	println(in.Result.Name)
	println(in.Result.Code)
}

func Error(in *api.Res_Error) {
	println(in.Error.Code)
	println(in.Error.Detil)
}

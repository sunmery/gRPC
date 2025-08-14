package main

import (
	"io"
	"net"

	"learn/api"

	"google.golang.org/grpc"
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

	err = s.Serve(l)
	if err != nil {
		return
	}
}

func (c *say) SayHelloList23(stream api.Say_SayHelloList23Server) error {
	var reply string
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		if err = stream.Send(&api.Res{Msg: reply}); err != nil {
			return err
		}
		// reply = handle(req.Name)
		reply = req.Name
	}
}

// func handle(s string) string {
// 	s = strings.ReplaceAll(s, "?", "!")
// 	s = strings.ReplaceAll(s, "吗", "")
// 	s = strings.ReplaceAll(s, "你", "我")
// 	s = strings.ReplaceAll(s, "我", "你")
// 	return s
// }

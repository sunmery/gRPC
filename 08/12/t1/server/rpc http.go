package main

import (
	"log"
	"net"
	"net/http"
	"net/rpc"

	helper "test1"
)

type ServiceA struct{}

func (s *ServiceA) Add(args *helper.Args, reply *int) error {
	*reply = args.X + args.Y
	return nil
}

func main() {
	// service := new(ServiceA)
	// err := rpc.Register(service)

	// s := &ServiceA{}
	// err := rpc.Register(s)

	var s ServiceA
	err := rpc.Register(&s)
	// err := rpc.Register(&ServiceA{})
	if err != nil {
		log.Fatal("Register error:", err)
	}
	rpc.HandleHTTP()
	listen, err3 := net.Listen("tcp", "localhost:9091")
	if err3 != nil {
		panic(err3)
	}
	log.Println("RPC server started on :8082...")
	err2 := http.Serve(listen, nil)
	if err2 != nil {
		panic(err2)
	}
}

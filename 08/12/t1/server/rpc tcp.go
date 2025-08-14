package main

import (
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"

	helper "test1"

	_ "test1" // 必须与服务端相同
)

type ServiceB struct{}

func (s *ServiceB) Add(args *helper.Args, reply *int) error {
	*reply = args.X + args.Y
	log.Printf("Processing: %d + %d", args.X, args.Y)
	return nil
}

func main() {
	// 注册服务
	if err := rpc.Register(&ServiceB{}); err != nil {
		log.Fatal("Register failed:", err)
	}

	// 启动TCP服务
	listener, err := net.Listen("tcp", ":9091")
	if err != nil {
		log.Fatal("Listen failed:", err)
	}
	defer listener.Close()
	log.Println("Server running on :9091")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Accept error:", err)
			continue
		}
		// gob协议
		// go rpc.ServeConn(conn)

		// JSON协议
		go rpc.ServeCodec(jsonrpc.NewServerCodec(conn))
	}
}

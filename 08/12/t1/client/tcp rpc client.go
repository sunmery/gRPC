package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"

	helper "test1"

	_ "test1" // 必须与服务端相同
)

func main() {
	// 连接服务端
	// gob协议
	// conn, err := rpc.Dail("tcp", "localhost:9091")

	// JSON协议
	conn, err := net.Dial("tcp", "localhost:9091")
	client := rpc.NewClientWithCodec(jsonrpc.NewClientCodec(conn))

	if err != nil {
		log.Fatal("Dial failed:", err)
	}
	defer client.Close()

	// 准备参数（必须用指针）
	args := &helper.Args{X: 3, Y: 5}
	var reply int

	// 调用远程方法
	if err := client.Call("ServiceB.Add", args, &reply); err != nil {
		log.Fatal("Call failed:", err)
	}

	fmt.Printf("Result: %d\n", reply) // 输出: Result: 8

	call := client.Go("ServiceB,Add", args, &reply, nil)
	call2 := <-call.Done
	log.Println(call2.Error)
	println(reply)
}

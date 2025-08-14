package main

import (
	"fmt"
	"net/rpc"

	helper "test1"
)

func main() {
	client, err := rpc.DialHTTP("tcp", "localhost:9091")
	if err != nil {
		panic(err)
	}
	args := helper.Args{
		X: 2,
		Y: 1,
	}
	var reply int
	fmt.Printf("s:%d\n", reply)
	err2 := client.Call("ServiceA.Add", &args, &reply)
	if err2 != nil {
		panic(err2)
	}
	fmt.Printf("s4:%d\n", reply)

	var reply2 int
	res := client.Go("ServiceA.Add", args, &reply, nil)
	reply3 := <-res.Done
	fmt.Printf("s1:%d\n", reply2)
	fmt.Printf("s2:%v\n", reply3)
}

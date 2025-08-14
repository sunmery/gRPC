package main

import (
	"encoding/json/v2"
	"fmt"
	"io/ioutil"
	"net/http"
)

type xparam struct {
	X int
	Y int
}

type Res struct {
	Data any
}

func add(x, y int) int {
	return x + y
}

func main() {
	http.HandleFunc("/add", addHandle)
}

func addHandle(w http.ResponseWriter, request *http.Request) {
	r, _ := ioutil.ReadAll(request.Body)
	var res int
	err := json.Unmarshal(r, &res)
	if err != nil {
		return
	}
	println(res)
	data, _ := json.Marshal(res)
	_, err = w.Write(data)
	if err != nil {
		return
	}
	fmt.Println("start")
}

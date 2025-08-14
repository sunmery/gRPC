package main

import (
	"context"

	"learn/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func main() {
	conn, err := grpc.NewClient("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return
	}
	defer conn.Close()

	client := api.NewBookShopClient(conn)

	// 更新的数据
	book := &api.Book{
		Id:        "",
		Title:     "1231",
		Author:    "123",
		PageCount: 10,
	}

	// 创建指定更新的字段路径
	mask, err := fieldmaskpb.New(book, "title", "author", "page_count")
	if err != nil {
		panic(err)
	}

	// 只传递需要更新的数据
	updateBookField, err := client.UpdateBookField(context.Background(), &api.Update{
		Book:        book,
		UpdateField: mask,
	})
	if err != nil {
		return
	}

	println(updateBookField.Message)
}

package main

import (
	"context"
	"fmt"
	"net"

	"learn/api"

	"google.golang.org/grpc"
)

type book struct {
	api.UnimplementedBookShopServer
}

func main() {
	l, err := net.Listen("tcp", ":9091")
	if err != nil {
		panic(err)
	}
	var opts []grpc.ServerOption
	conn := grpc.NewServer(opts...)

	api.RegisterBookShopServer(conn, &book{})

	err = conn.Serve(l)
	if err != nil {
		panic(err)
	}
}

func (c *book) UpdateBookField(ctx context.Context, in *api.Update) (*api.Reply, error) {
	book := &api.Book{}
	for _, path := range in.UpdateField.Paths {
		switch path {
		case "title":
			println(1)
			book.Title = in.Book.Title
		case "author":
			book.Author = in.Book.Author
			println(2)
		case "page_count":
			book.PageCount = in.Book.PageCount
		case "isbn":
			book.Isbn = in.Book.Isbn
		default:
			println(3)
		}
	}

	return &api.Reply{
		Message: fmt.Sprintf("books:%+v", book),
	}, nil
}

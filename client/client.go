package main

import (
	"context"
	"io"
	"log"
	"time"

	pb "github.com/ezrachai/grpc-todo/todo-proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main(){

	conn, err := grpc.NewClient("localhost:9001", grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal("Failed to connect to gRPC server")
	}

	defer conn.Close()

	c := pb.NewTodoServiceClient(conn)

	ctx , cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err = c.CreateTodo(ctx, &pb.TodoItem{
		Id: "-1",
		Title: "Do Laundry",
	})

	if err != nil {
		log.Fatalf("Failed to create todo: %v", err)
	}

	_, err = c.CreateTodo(ctx, &pb.TodoItem{
		Id: "-1",
		Title: "Watch TV",
	})
	
	if err != nil {
		log.Fatalf("Failed to create todo: %v", err)
	}

	_, err = c.CreateTodo(ctx, &pb.TodoItem{
		Id: "-1",
		Title: "Youtube",
	})

	if err != nil {
		log.Fatalf("Failed to create todo: %v", err)
	}

	todosStream, err := c.ReadTodosStream(ctx, &pb.Void{})

	if err != nil {
		log.Fatalf("Failed to read todos: %v", err)
	}

	todos := make(chan *pb.TodoItem)

	go func() {
		defer close(todos)
		for {
			res, err := todosStream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				return
			}
			todos <- res
		}
	}()

	for item := range todos {
		log.Printf("Received Todo: %v", item)
	}
}
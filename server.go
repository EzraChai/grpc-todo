package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "github.com/ezrachai/grpc-todo/todo-proto"
	"google.golang.org/grpc"
)

type server struct  {
	pb.UnimplementedTodoServiceServer
}

var m = make(map[int]*pb.TodoItem)
var currentId = 0

func (s *server) CreateTodo(ctx context.Context, todoItem *pb.TodoItem) (*pb.TodoItem, error) {
	todoItem.Id = fmt.Sprint(currentId)
	m[currentId] = todoItem
	currentId++
	return todoItem, nil
}

func (s *server) ReadTodos(context.Context, *pb.Void) (*pb.TodoItems, error) {
	var todos pb.TodoItems
	for _, todo := range m {
		todos.Items = append(todos.Items, todo)
	}
	return &todos, nil
}

func (s *server) ReadTodosStream(voidParams *pb.Void,stream grpc.ServerStreamingServer[pb.TodoItem]) error {
	for _, todo := range m {
		stream.Send(todo)
	}
	return nil
}

func main(){

	lis, err := net.Listen("tcp", ":9001")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer:= grpc.NewServer()

	pb.RegisterTodoServiceServer(grpcServer, &server{})

	err = grpcServer.Serve(lis)
	if err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}

}
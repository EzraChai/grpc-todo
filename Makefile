gen:
	@protoc \
	--go_out=./todo-proto \
	--go_opt=paths=source_relative \
	--go-grpc_out=./todo-proto \
	--go-grpc_opt=paths=source_relative \
	todo.proto

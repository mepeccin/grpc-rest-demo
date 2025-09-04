package server

import (
	context "context"
	fmt "fmt"

	hellov1 "example.com/grpc-demo/api/proto/hello/v1"
)

type GreeterServer struct {
	hellov1.UnimplementedGreeterServer
}

func (s *GreeterServer) SayHello(ctx context.Context, req *hellov1.HelloRequest) (*hellov1.HelloReply, error) {
	name := req.GetName()
	if name == "" {
		name = "world"
	}
	return &hellov1.HelloReply{Message: fmt.Sprintf("Hello, %s!", name)}, nil
}

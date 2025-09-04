# gRPC + REST (grpc-gateway) Hello World

This minimal example shows a gRPC service exposed via REST using grpc-gateway.

Structure:
- api/proto/hello/v1/hello.proto: service definition with HTTP annotations
- internal/server/greeter.go: gRPC service implementation
- cmd/server/main.go: launches gRPC server and REST gateway

Getting started:
1) Install buf/protoc plugins (or use local protoc):
   - brew install bufbuild/buf/buf protobuf
   - go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   - go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   - go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
   - go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

2) Fetch google/api/annotations.proto include path (via buf or submodule). Simpler: use buf to handle deps.

3) Generate code:
   - Option A (buf):
     buf mod init (skip if buf.yaml already exists)
     buf generate
   - Option B (protoc):
     protoc -I. -I$(go env GOPATH)/pkg/mod -I/path/to/googleapis \
       --go_out=. --go-grpc_out=. \
       --grpc-gateway_out=. --grpc-gateway_opt logtostderr=true \
       api/proto/hello/v1/hello.proto

4) Run:
   go mod tidy
   go run ./cmd/server

Test:
- REST: curl "http://localhost:8080/v1/hello/world"
- gRPC: use grpcurl: grpcurl -plaintext -d '{"name":"world"}' localhost:50051 hello.v1.Greeter/SayHello

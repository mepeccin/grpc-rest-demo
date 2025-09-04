PROTO_DIR=api/proto

.PHONY: deps gen run

deps:
	@echo "Installing protogen plugins..."
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	@go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	@brew list buf || brew install bufbuild/buf/buf


gen:
	buf mod update || true
	buf generate

run:
	go mod tidy
	go run ./cmd/server

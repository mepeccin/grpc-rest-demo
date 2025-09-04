package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	hellov1 "example.com/grpc-demo/api/proto/hello/v1"
	"example.com/grpc-demo/internal/server"
)

var (
	grpcAddr = flag.String("grpc", ":50051", "gRPC listen address")
	httpAddr = flag.String("http", ":8080", "HTTP (REST) listen address")
)

func runGRPC() (*grpc.Server, net.Listener, error) {
	lis, err := net.Listen("tcp", *grpcAddr)
	if err != nil {
		return nil, nil, err
	}
	gs := grpc.NewServer()
	hellov1.RegisterGreeterServer(gs, &server.GreeterServer{})
	// Enable server reflection for tooling like grpcurl
	reflection.Register(gs)
	return gs, lis, nil
}

func runREST(ctx context.Context) (*http.Server, error) {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	// Register the handler that proxies REST to our gRPC service
	if err := hellov1.RegisterGreeterHandlerFromEndpoint(ctx, mux, *grpcAddr, opts); err != nil {
		return nil, err
	}
	h := &http.Server{Addr: *httpAddr, Handler: mux}
	return h, nil
}

func main() {
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gs, lis, err := runGRPC()
	if err != nil {
		log.Fatalf("failed to start gRPC server: %v", err)
	}
	go func() {
		log.Printf("gRPC listening on %s", *grpcAddr)
		if err := gs.Serve(lis); err != nil {
			log.Fatalf("gRPC server error: %v", err)
		}
	}()

	h, err := runREST(ctx)
	if err != nil {
		log.Fatalf("failed to start REST gateway: %v", err)
	}
	log.Printf("REST listening on %s", *httpAddr)
	if err := h.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("REST server error: %v", err)
	}
}

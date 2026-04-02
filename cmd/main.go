package main

import (
	"log"
	"net"
	"os"

	"google.golang.org/grpc"

	"github.com/Julia-git25/balancer/internal/service"
	"github.com/Julia-git25/balancer/proto"
)

func main() {
	cdnHost := os.Getenv("CDN_HOST")

	list, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	proto.RegisterServiceServer(grpcServer, service.NewServer(cdnHost))

	log.Println("старт :8080")
	if err := grpcServer.Serve(list); err != nil {
		log.Fatal(err)
	}
}

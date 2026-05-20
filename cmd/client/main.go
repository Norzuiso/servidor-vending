package main

import (
	"log"
	"net"

	vendingv1 "github.com/Norzuiso/protocol/gen/go/vending/v1"
	"github.com/Norzuiso/servidor/internal/vending"
	"google.golang.org/grpc"
)

func main() {
	listen, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	vendingv1.RegisterVendingMachineServiceServer(grpcServer, vending.NewServer())

	log.Println("Server listening port :50051")
	if err := grpcServer.Serve(listen); err != nil {
		log.Fatal(err)
	}

}

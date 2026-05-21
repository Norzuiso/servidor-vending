package main

import (
	"context"
	"log"

	vendingv1 "github.com/Norzuiso/protocol/gen/go/vending/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := vendingv1.NewVendingMachineServiceClient(conn)

	response, err := client.ListProducts(context.Background(), &vendingv1.ListProductsRequest{})
	if err != nil {
		log.Fatal(err)
	}
	for _, product := range response.Items {
		log.Printf("producto %s: %d", product.GetName(), product.GetStock())
	}

	responseDispense, err := client.DispenseProduct(context.Background(),
		&vendingv1.DispenseProductRequest{ProductId: 1})
	if err != nil {
		log.Fatal(err)
	}
	log.Println(responseDispense)

	response, err = client.ListProducts(context.Background(), &vendingv1.ListProductsRequest{})
	if err != nil {
		log.Print(err)
	}
	for _, product := range response.Items {
		log.Printf("producto %s: %d", product.GetName(), product.GetStock())
	}
	responseDispense, err = client.DispenseProduct(context.Background(),
		&vendingv1.DispenseProductRequest{ProductId: 10})
	if err != nil {
		log.Print(err)
	}
}

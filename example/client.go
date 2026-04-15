package main

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "nearby-locations/pb"
)

type clients struct {
	state pb.StateServiceClient
	city  pb.CityServiceClient
}

func newClients(addr string) (*clients, *grpc.ClientConn) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to %s: %v", addr, err)
	}

	return &clients{
		state: pb.NewStateServiceClient(conn),
		city:  pb.NewCityServiceClient(conn),
	}, conn
}

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"
)

func main() {
	addr := flag.String("addr", "localhost:50051", "gRPC server address")
	flag.Parse()

	fmt.Printf("Connecting to gRPC server at %s ...\n", *addr)

	c, conn := newClients(*addr)
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("close connection: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	runStateExamples(ctx, c.state)
	// runCityExamples(ctx, c.state, c.city)

	fmt.Println("\nAll examples done.")
}

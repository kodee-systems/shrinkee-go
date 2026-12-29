package main

import (
	"context"
	"log"
	"os"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	client, err := shrinkee.New(os.Getenv("SHRINKEE_API_KEY"))
	if err != nil {
		return err
	}
	file := shrinkee.File{Path: "photo.jpg"}
	client.Optimize(ctx, file, shrinkee.ProcessOptions{Format: "webp", IdempotencyKey: "product-1042-main"})
	return nil
}

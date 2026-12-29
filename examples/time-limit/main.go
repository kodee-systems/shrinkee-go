package main

import (
	"context"
	"log"
	"os"
	"time"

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
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second) // the whole call, retries included
	defer cancel()

	result, err := client.Optimize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ProcessOptions{Format: "webp"})
	if err != nil {
		return err
	}
	return os.WriteFile("photo.webp", result.Data, 0o644)
}

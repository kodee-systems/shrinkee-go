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
	result, err := client.Resize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ResizeOptions{
		Width:  shrinkee.Int(400),
		Height: shrinkee.Int(400),
		Format: "webp",
	})
	if err != nil {
		return err
	}
	return os.WriteFile("thumb.webp", result.Data, 0o644)
}

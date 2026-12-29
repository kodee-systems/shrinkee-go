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
	result, err := client.Optimize(ctx, shrinkee.File{Path: "IMG_0042.heic"}, shrinkee.ProcessOptions{
		Format:  "jpeg",
		Quality: shrinkee.Int(80),
	})
	if err != nil {
		return err
	}
	return os.WriteFile("IMG_0042.jpg", result.Data, 0o644)
}

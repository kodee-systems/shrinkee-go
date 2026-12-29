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
	for _, format := range []string{"webp", "avif"} {
		result, err := client.Optimize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ProcessOptions{Format: format})
		if err != nil {
			return err
		}
		if err := os.WriteFile("photo."+format, result.Data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

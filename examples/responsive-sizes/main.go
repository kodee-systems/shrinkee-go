package main

import (
	"context"
	"fmt"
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
	for _, width := range []int{400, 800, 1600} {
		result, err := client.Resize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ResizeOptions{
			Width:  shrinkee.Int(width),
			Format: "webp",
		})
		if err != nil {
			return err
		}
		if err := os.WriteFile(fmt.Sprintf("photo-%d.webp", width), result.Data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

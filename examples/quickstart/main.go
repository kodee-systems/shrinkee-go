package main

import (
	"context"
	"fmt"
	"log"
	"os"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func main() {
	ctx := context.Background()
	client, err := shrinkee.New(os.Getenv("SHRINKEE_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	photo, err := os.ReadFile("photo.jpg")
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.Optimize(ctx, shrinkee.File{Bytes: photo}, shrinkee.ProcessOptions{Format: "webp"})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("photo.webp", result.Data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("photo.jpg %d bytes -> photo.webp %d bytes\n", len(photo), len(result.Data))
}

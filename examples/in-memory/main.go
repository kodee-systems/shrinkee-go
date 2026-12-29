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
	data, err := os.ReadFile("photo.jpg")
	if err != nil {
		return err
	}
	file := shrinkee.File{Bytes: data} // or File{Reader: r} for any io.Reader
	result, err := client.Optimize(ctx, file, shrinkee.ProcessOptions{Format: "webp"})
	if err != nil {
		return err
	}
	fmt.Println(len(result.Data), result.ContentType) // []byte, "image/webp"
	return nil
}

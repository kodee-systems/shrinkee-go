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
	result, err := client.Optimize(ctx, shrinkee.File{Path: "logo.png"}, shrinkee.ProcessOptions{})
	if err != nil {
		return err
	}
	if result.OriginalKept {
		fmt.Println("Already as small as it gets, not billed")
		return nil
	}
	return os.WriteFile("logo.png", result.Data, 0o644)
}

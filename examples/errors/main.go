package main

import (
	"context"
	"errors"
	"log"
	"os"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func main() {
	client, err := shrinkee.New(os.Getenv("SHRINKEE_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	if err := run(context.Background(), client); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, client *shrinkee.Client) error {
	_, err := client.Optimize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ProcessOptions{Format: "webp"})

	var apiErr *shrinkee.APIError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &apiErr) && apiErr.Status == 402:
		log.Println("API billing or a card is needed: https://shrinkee.com/dashboard/billing")
	case errors.As(err, &apiErr):
		log.Printf("%d %s: %s (request %s)", apiErr.Status, apiErr.Code, apiErr.Message, apiErr.RequestID)
	default:
		return err
	}
	return nil
}

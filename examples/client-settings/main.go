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
	client, err := shrinkee.New(
		os.Getenv("SHRINKEE_API_KEY"),
		shrinkee.WithTimeout(60*time.Second), // one attempt
		shrinkee.WithMaxRetries(2),           // extra attempts; without it ProcessMany uses 5
	)
	if err != nil {
		return err
	}
	who, err := client.Whoami(ctx)
	if err != nil {
		return err
	}
	log.Println(who.WorkspaceName)
	return nil
}

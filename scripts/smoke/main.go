// One run against the real API. Not part of go test.
//
//	SHRINKEE_API_KEY=... go run ./scripts/smoke
package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"path/filepath"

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
	fixture := filepath.Join("fixtures", "sample-400x300.png")

	identity, err := client.Whoami(ctx)
	if err != nil {
		return err
	}
	fmt.Println("whoami workspace=" + identity.WorkspaceName)

	image, err := client.Optimize(ctx, shrinkee.File{Path: fixture}, shrinkee.ProcessOptions{Format: "png"})
	if err := report("optimize", image, err); err != nil {
		return err
	}

	options := shrinkee.ResizeOptions{Width: shrinkee.Int(200), Height: shrinkee.Int(150), Format: "png"}
	image, err = client.Resize(ctx, shrinkee.File{Path: fixture}, options)
	if err := report("resize", image, err); err != nil {
		return err
	}

	files := shrinkee.Slice(shrinkee.File{Path: fixture}, shrinkee.File{Path: fixture}, shrinkee.File{Path: fixture})
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results, err := client.ProcessMany(ctx, files, shrinkee.ManyOptions{Format: "png"})
	if err != nil {
		return err
	}
	for item := range results {
		if !item.OK {
			return item.Err
		}
		if err := report("processMany", item.Result, nil); err != nil {
			return err
		}
	}
	return nil
}

// report prints the size of a PNG answer, read from its header.
func report(name string, image *shrinkee.ImageResult, err error) error {
	if err != nil {
		return err
	}
	data := image.Data
	if len(data) < 24 || string(data[:4]) != "\x89PNG" {
		return fmt.Errorf("%s: the answer is not a PNG", name)
	}
	width, height := binary.BigEndian.Uint32(data[16:20]), binary.BigEndian.Uint32(data[20:24])
	fmt.Printf("%s %dx%d %d bytes %s\n", name, width, height, len(data), image.ContentType)
	return nil
}

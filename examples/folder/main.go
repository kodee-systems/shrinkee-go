package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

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
	paths, err := filepath.Glob("photos/*")
	if err != nil {
		return err
	}
	if err := os.MkdirAll("optimized", 0o755); err != nil {
		return err
	}

	var files []shrinkee.File
	for _, path := range paths {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			files = append(files, shrinkee.File{Path: path})
		}
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // ends the run if we return early

	results, err := client.ProcessMany(ctx, shrinkee.Slice(files...), shrinkee.ManyOptions{
		Format:      "webp",
		Quality:     shrinkee.Int(80),
		Concurrency: 8,
	})
	if err != nil {
		return err
	}
	for item := range results {
		if !item.OK {
			log.Printf("%s: %s %s", item.ID, item.Err.Code, item.Err.Message)
			continue
		}
		name := strings.TrimSuffix(filepath.Base(item.ID), filepath.Ext(item.ID))
		if err := os.WriteFile(filepath.Join("optimized", name+".webp"), item.Result.Data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

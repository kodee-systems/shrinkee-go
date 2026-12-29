package shrinkee_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func TestAMissingFileKeepsItsOwnError(t *testing.T) {
	api := newStub(t)
	missing := shrinkee.File{Path: "no/such/file.png"}
	_, err := api.client(t).Optimize(context.Background(), missing, shrinkee.ProcessOptions{})
	var pathError *fs.PathError
	if !errors.As(err, &pathError) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	result := collect(t, api.client(t), shrinkee.ManyOptions{}, missing)[0]
	if result.Err.Code != "INVALID_REQUEST" || !errors.Is(result.Err, fs.ErrNotExist) {
		t.Fatal(result.Err)
	}
	if len(api.made()) != 0 {
		t.Fatal("a request was sent")
	}
}

func TestAnEmptyOrAmbiguousFileIsRefused(t *testing.T) {
	api := newStub(t)
	files := []shrinkee.File{
		{},
		{Bytes: []byte{}},
		{Reader: bytes.NewReader(nil)},
		{Bytes: []byte("x"), Path: "photo.png"},
	}
	for _, file := range files {
		_, err := api.client(t).Optimize(context.Background(), file, shrinkee.ProcessOptions{})
		if code(err) != "INVALID_REQUEST" {
			t.Fatal(file, err)
		}
	}
	for _, result := range collect(t, api.client(t), shrinkee.ManyOptions{}, files...) {
		if result.Err.Code != "INVALID_REQUEST" {
			t.Fatal(result.ID, result.Err)
		}
	}
	if len(api.made()) != 0 {
		t.Fatal("a request was sent")
	}
}

func TestWrongOptionsAreRefused(t *testing.T) {
	api := newStub(t)
	client, ctx := api.client(t), context.Background()
	for _, options := range []shrinkee.ProcessOptions{
		{Quality: shrinkee.Int(0)}, {Quality: shrinkee.Int(101)}, {Format: "gif"}, {MaxWidth: shrinkee.Int(0)},
	} {
		if _, err := client.Process(ctx, smallFile(), options); code(err) != "INVALID_REQUEST" {
			t.Fatal(options, err)
		}
	}
	for _, options := range []shrinkee.ResizeOptions{{}, {Width: shrinkee.Int(1), ResizeMode: "stretch"}} {
		if _, err := client.Resize(ctx, smallFile(), options); code(err) != "INVALID_REQUEST" {
			t.Fatal(options, err)
		}
	}
	_, err := client.Optimize(ctx, smallFile(), shrinkee.ProcessOptions{IdempotencyKey: "short"})
	if code(err) != "INVALID_IDEMPOTENCY_KEY" || len(api.made()) != 0 {
		t.Fatal(err)
	}
}

func TestManyRefusesWrongOptionsBeforeItReadsAFile(t *testing.T) {
	ten := shrinkee.Int(10)
	wrong := []shrinkee.ManyOptions{
		{Quality: shrinkee.Int(101)},
		{Concurrency: -1},
		{Concurrency: 17},
		{Operation: "crop"},
		{Width: ten},
		{Operation: "resize", Width: ten, MaxWidth: ten},
	}
	client := newStub(t).client(t)
	files := shrinkee.Files(func(func(shrinkee.File) bool) { t.Error("the input was read") })
	for _, options := range wrong {
		if _, err := client.ProcessMany(context.Background(), files, options); code(err) != "INVALID_REQUEST" {
			t.Fatal(options, err)
		}
	}
}

type huge struct{}

func (huge) Seek(offset int64, whence int) (int64, error) {
	if whence == 2 {
		return shrinkee.MaxFileBytes + 1, nil
	}
	return 0, nil
}

func (huge) Read([]byte) (int, error) { panic("the file was read") }

func TestAFileOverTheLimitFailsWithoutARequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "huge.bin")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, shrinkee.MaxFileBytes+1); err != nil {
		t.Fatal(err)
	}
	api := newStub(t)
	for _, result := range collect(t, api.client(t), shrinkee.ManyOptions{}, shrinkee.File{Path: path},
		shrinkee.File{Reader: huge{}}) {
		if result.Err.Code != "HTTP_LIMIT_EXCEEDED" || result.Err.Details["local"] != true {
			t.Fatal(result.Err)
		}
	}
	if len(api.made()) != 0 {
		t.Fatal("a request was sent")
	}
}

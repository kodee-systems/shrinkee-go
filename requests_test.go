package shrinkee_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func TestProcessSendsTheFileAndTheOptions(t *testing.T) {
	api := newStub(t, imageReply("X-Request-Id", "req_1"))
	options := shrinkee.ProcessOptions{
		Format: "webp", Quality: shrinkee.Int(80), MaxWidth: shrinkee.Int(640), MaxHeight: shrinkee.Int(480),
	}
	result, err := api.client(t).Process(context.Background(), smallFile(), options)
	if err != nil {
		t.Fatal(err)
	}
	if string(result.Data) != "ok-image" || result.ContentType != "image/webp" || result.RequestID != "req_1" {
		t.Fatalf("%+v", result)
	}
	sent := api.made()[0]
	if sent.method != http.MethodPost || sent.path != "/v1/process" {
		t.Fatal(sent.method, sent.path)
	}
	if sent.header.Get("Authorization") != "Bearer test-key" {
		t.Fatal(sent.header)
	}
	for name, want := range map[string]string{"format": "webp", "quality": "80", "max_width": "640", "max_height": "480"} {
		if got := sent.field(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if !strings.Contains(sent.body, "\r\n\r\nimg\r\n") {
		t.Fatal(sent.body)
	}
}

func TestResizeAndOptimizeHaveTheirOwnEndpoints(t *testing.T) {
	api := newStub(t)
	client, ctx := api.client(t), context.Background()
	resize := shrinkee.ResizeOptions{Width: shrinkee.Int(320), ResizeMode: "cover"}
	if _, err := client.Resize(ctx, smallFile(), resize); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Optimize(ctx, smallFile(), shrinkee.ProcessOptions{}); err != nil {
		t.Fatal(err)
	}
	calls := api.made()
	if calls[0].path != "/v1/resize" || calls[0].field("resize_mode") != "cover" || calls[1].path != "/v1/optimize" {
		t.Fatal(calls)
	}
}

func TestAPathAndAReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "photo.png")
	if err := os.WriteFile(path, []byte("from disk"), 0o600); err != nil {
		t.Fatal(err)
	}
	api := newStub(t)
	client, ctx := api.client(t), context.Background()
	files := []shrinkee.File{{Path: path}, {Reader: bytes.NewReader([]byte("from a reader")), Name: "scan.png"}}
	for _, file := range files {
		if _, err := client.Optimize(ctx, file, shrinkee.ProcessOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range []string{`filename="photo.png"`, `filename="scan.png"`} {
		if !strings.Contains(api.made()[i].body, want) {
			t.Fatal(api.made()[i].body)
		}
	}
}

func TestAFileNameCannotBreakOutOfItsHeader(t *testing.T) {
	api := newStub(t)
	file := smallFile()
	file.Name = "a\"b\r\nX-Injected: 1.png"
	if _, err := api.client(t).Optimize(context.Background(), file, shrinkee.ProcessOptions{}); err != nil {
		t.Fatal(err)
	}
	if body := api.made()[0].body; strings.Contains(body, "\r\nX-Injected") || !strings.Contains(body, `a\"b`) {
		t.Fatal(body)
	}
}

func TestOriginalKept(t *testing.T) {
	api := newStub(t, imageReply("X-Shrinkee-Result", "original-kept"))
	result, err := api.client(t).Process(context.Background(), smallFile(), shrinkee.ProcessOptions{})
	if err != nil || !result.OriginalKept {
		t.Fatal(result, err)
	}
}

func TestWhoami(t *testing.T) {
	answer := imageReply("Content-Type", "application/json")
	answer.body = `{"userId":"u","apiKeyId":"k","accountId":"a","organization":"Kodee","workspaceId":"ws_1"}`
	api := newStub(t, answer)
	identity, err := api.client(t).Whoami(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if identity.Organization != "Kodee" || identity.WorkspaceName != "ws_1" || api.made()[0].method != http.MethodGet {
		t.Fatalf("%+v", identity)
	}
}

func TestPrintingAClientNeverShowsTheKey(t *testing.T) {
	client, err := shrinkee.New("shk_secret_value")
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"%v", "%+v", "%#v"} {
		for _, value := range []any{client, *client} {
			if printed := fmt.Sprintf(format, value); strings.Contains(printed, "secret") {
				t.Errorf("%s shows the key: %s", format, printed)
			}
		}
	}
}

func TestWithTimeoutDoesNotChangeTheCallersHTTPClient(t *testing.T) {
	own := &http.Client{Timeout: time.Minute}
	orders := [][]shrinkee.Option{
		{shrinkee.WithHTTPClient(own), shrinkee.WithTimeout(time.Second)},
		{shrinkee.WithTimeout(time.Second), shrinkee.WithHTTPClient(own)},
	}
	for _, options := range orders {
		if _, err := shrinkee.New("test-key", options...); err != nil {
			t.Fatal(err)
		}
		if own.Timeout != time.Minute {
			t.Fatal(own.Timeout)
		}
	}
}

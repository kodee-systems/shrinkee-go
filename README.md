![Shrinkee](https://shrinkee.com/brand/readme-header-1280x320.png)

# Shrinkee Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/kodee-systems/shrinkee-go.svg)](https://pkg.go.dev/github.com/kodee-systems/shrinkee-go) [![CI](https://github.com/kodee-systems/shrinkee-go/actions/workflows/ci.yml/badge.svg)](https://github.com/kodee-systems/shrinkee-go/actions/workflows/ci.yml) [![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8)](https://go.dev) [![License: MIT](https://img.shields.io/badge/license-MIT-blue)](https://github.com/kodee-systems/shrinkee-go/blob/main/LICENSE)

Use the [Shrinkee](https://shrinkee.com) API from Go to compress, convert, and resize images. Send JPEG, PNG, WebP, AVIF, JPEG XL, HEIC, TIFF, or GIF. Get back an optimized JPEG, PNG, WebP, AVIF, or JPEG XL. Processing runs on Shrinkee's servers, so you don't have to run or scale it yourself.

- **No image libraries to install.** HEIC, AVIF, and JPEG XL work without native codecs on your machine.
- **No gain, no charge.** When the format and the dimensions stay the same and the image can't get smaller, you get the original back and it isn't billed.
- **Safe retries.** Server-busy responses and network errors are retried automatically, and the same job isn't billed twice.
- **Whole folders.** `ProcessMany` processes up to 16 images at a time and yields each result as soon as it's ready.
- **No dependencies** outside the standard library.

Go 1.21 or newer.

## Quickstart

1. Create a key at [shrinkee.com/dashboard/api](https://shrinkee.com/dashboard/api). 100 images a month free, no card. After that from 5 USD a month, 2.95 USD per 1,000 images ([Pricing](#pricing)).
2. Set the environment variable `SHRINKEE_API_KEY`: `export SHRINKEE_API_KEY="..."` on macOS and Linux, `$env:SHRINKEE_API_KEY = "..."` in PowerShell.
3. Install the package and put a `photo.jpg` in the project folder.

```bash
go mod init example.com/app
go get github.com/kodee-systems/shrinkee-go
```

Save this as `main.go` and run it with `go run .`:

```go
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
```

It writes `photo.webp` and prints both sizes.

## Common tasks

These snippets use the `client` and `ctx` from the quickstart, inside a function that returns an `error`. Imports are omitted for brevity. Complete programs are in [`examples/`](https://github.com/kodee-systems/shrinkee-go/tree/main/examples).

### Convert HEIC photos to JPEG

Convert iPhone photos to JPEG for wider compatibility.

```go
result, err := client.Optimize(ctx, shrinkee.File{Path: "IMG_0042.heic"}, shrinkee.ProcessOptions{
	Format:  "jpeg",
	Quality: shrinkee.Int(80),
})
if err != nil {
	return err
}
return os.WriteFile("IMG_0042.jpg", result.Data, 0o644)
```

### Make WebP and AVIF

Create both formats from the same image.

```go
for _, format := range []string{"webp", "avif"} {
	result, err := client.Optimize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ProcessOptions{Format: format})
	if err != nil {
		return err
	}
	if err := os.WriteFile("photo."+format, result.Data, 0o644); err != nil {
		return err
	}
}
```

### Make a thumbnail

The image fits inside the box and keeps its proportions. Nothing is cropped or enlarged.

```go
result, err := client.Resize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ResizeOptions{
	Width:  shrinkee.Int(400),
	Height: shrinkee.Int(400),
	Format: "webp",
})
if err != nil {
	return err
}
return os.WriteFile("thumb.webp", result.Data, 0o644)
```

### Make sizes for `srcset`

If you set only the width, the height is calculated to keep the proportions. Each size is billed as one image.

```go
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
```

### Shrink without changing the format

Omit `Format` to keep the format of a JPEG, PNG, WebP, AVIF, or JPEG XL. HEIC, TIFF, and GIF become JPEG.

```go
result, err := client.Optimize(ctx, shrinkee.File{Path: "logo.png"}, shrinkee.ProcessOptions{})
if err != nil {
	return err
}
if result.OriginalKept {
	fmt.Println("Already as small as it gets, not billed")
	return nil
}
return os.WriteFile("logo.png", result.Data, 0o644)
```

### Work with bytes instead of files

Use this when the image is already in memory, for example after an upload or a download from object storage.

```go
file := shrinkee.File{Bytes: data} // or File{Reader: r} for any io.Reader
result, err := client.Optimize(ctx, file, shrinkee.ProcessOptions{Format: "webp"})
if err != nil {
	return err
}
fmt.Println(len(result.Data), result.ContentType) // []byte, "image/webp"
```

### Process a whole folder

A failed image doesn't stop the others. Only a 401, 402, or 403, or `DAILY_CAP_REACHED` stops the run.

```go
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
```

Files that differ only in the extension get the same output name here, so add something to the name if your folder has such pairs.

### Optimize uploads

A handler for net/http. It returns 413 or 422 when the API rejects the image and 502 for any other error, and logs the details on the server.

`net/http` is part of Go, so there is nothing extra to install.

```go
http.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 51<<20) // 50 MiB image plus the form around it
	file, _, err := r.FormFile("image")
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "The image is larger than 50 MiB", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "Send an image in the field 'image'", http.StatusBadRequest)
		return
	}
	defer file.Close()

	result, err := client.Optimize(r.Context(), shrinkee.File{Reader: file}, shrinkee.ProcessOptions{Format: "webp"})
	if err != nil {
		log.Println(err)
		status := http.StatusBadGateway
		var apiErr *shrinkee.APIError
		if errors.As(err, &apiErr) && (apiErr.Status == 413 || apiErr.Status == 422) {
			status = apiErr.Status
		}
		http.Error(w, "The image could not be processed", status)
		return
	}
	w.Header().Set("Content-Type", result.ContentType)
	w.Write(result.Data)
})
```

This is a minimal example. Anyone who can reach the endpoint can use up your API budget. Before you make it public, require a sign-in or add rate limiting. Each image is held in memory while it is processed, so also limit how many uploads run at once.

### Handle errors

The SDK returns API errors as `*shrinkee.APIError`.

```go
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
```

### Set a time limit or cancel

The default timeout for one attempt is 60 seconds.

```go
ctx, cancel := context.WithTimeout(ctx, 20*time.Second) // the whole call, retries included
defer cancel()

result, err := client.Optimize(ctx, shrinkee.File{Path: "photo.jpg"}, shrinkee.ProcessOptions{Format: "webp"})
```

`WithTimeout` on the client limits one attempt. Every method takes a `context.Context`; cancel it to end a call or a `ProcessMany` run.

## API

### Client

To set your own values, create the client like this instead of the client above.

```go
client, err := shrinkee.New(
	os.Getenv("SHRINKEE_API_KEY"),
	shrinkee.WithTimeout(60*time.Second), // one attempt
	shrinkee.WithMaxRetries(2),           // extra attempts; without it ProcessMany uses 5
)
```

### Methods

| Method | Returns | What it does |
| --- | --- | --- |
| `Optimize(ctx, file, ProcessOptions)` | `(*ImageResult, error)` | Compress an image, or convert it to another format |
| `Process(ctx, file, ProcessOptions)` | `(*ImageResult, error)` | The same as `Optimize` |
| `Resize(ctx, file, ResizeOptions)` | `(*ImageResult, error)` | Resize an image, and optionally convert it |
| `ProcessMany(ctx, files, ManyOptions)` | `(<-chan FileResult, error)` | Process many images, one request each. Results arrive in the order they finish |
| `Whoami(ctx)` | `(*Whoami, error)` | Show which workspace the key belongs to. A quick way to test a key |

`file` is `File{Path: ...}`, `File{Bytes: ...}`, or `File{Reader: ...}`. Whole numbers in options are pointers, so that "not set" is possible: `shrinkee.Int(80)`.

### Options

| Option | Used by | Meaning |
| --- | --- | --- |
| `Format` | all | `webp`, `avif`, `jpeg`, `png`, or `jxl`. Default: the input format; HEIC, TIFF, and GIF become JPEG |
| `Quality` | all | 1 to 100, default 75. PNG is lossless and ignores it. JPEG XL is lossless at 100 |
| `MaxWidth`, `MaxHeight` | `Optimize` | Maximum width and height in pixels. An image already within both limits isn't resized |
| `Width`, `Height` | `Resize` | Target size in pixels. At least one is required |
| `ResizeMode` | `Resize` | `fit` (default) keeps the image inside the box. `cover` fills the box, so one side can be longer than requested |
| `IdempotencyKey` | single calls | Your own key for this job, 8 to 128 characters. Default: a new key for each call |

`contain` and `inside` do the same as `fit`; `outside` does the same as `cover`. No mode crops the image.

### Result

| Field | Type | Meaning |
| --- | --- | --- |
| `Data` | `[]byte` | The image |
| `ContentType` | `string` | For example `image/webp` |
| `OriginalKept` | `bool` | `true` when the original came back and was not billed |
| `RequestID` | `string` | Include it when you contact support |

Each `FileResult` has `ID`, `OK`, `Result` and `Err`. `ID` is the path, or your own from `File{ID: ...}`. Read the channel to the end, or cancel the context. Set `OnResult` to a function that is called with each item as well, one call at a time, for example to show progress.

### Errors

`*shrinkee.APIError` has `Status`, `Code`, `Message`, `Details`, `RetryAfter`, and `RequestID`. The most common errors:

| Status | Code | Why | What to do |
| --- | --- | --- | --- |
| 401 | `E_AUTH_INVALID_API_KEY`, `MISSING_API_KEY` | The key is wrong, revoked, or empty | Check `SHRINKEE_API_KEY` |
| 402 | `API_FREE_LIMIT_REACHED` | The 100 free images of the month are used | [Turn on API billing](https://shrinkee.com/dashboard/api), or wait for the next month |
| 402 | `API_SUBSCRIPTION_REQUIRED` | The workspace has no API billing and no free images | [Turn it on](https://shrinkee.com/dashboard/api) |
| 403 | `API_EMAIL_NOT_CONFIRMED` | Free images wait for the e-mail address to be confirmed | [Send the mail again](https://shrinkee.com/dashboard/api) |
| 402 | `PAYMENT_METHOD_REQUIRED` | There is no card on file | [Add one](https://shrinkee.com/dashboard/billing) |
| 409 | `IDEMPOTENCY_KEY_REUSED` | You already used this key for a different file or different options | Use a new key |
| 413 | `HTTP_LIMIT_EXCEEDED` | The file or its dimensions are too large | See [Limits](#limits) |
| 422 | `HTTP_DECODE_FAILED`, `HTTP_INVALID_IMAGE` | The file isn't an image we can read | Check the file |
| 429 | `SERVER_BUSY`, `MINUTE_CAP_REACHED`, `HOURLY_CAP_REACHED` | The service is busy, or the workspace reached its limit per minute or hour | Retried for you |
| 429 | `DAILY_CAP_REACHED` | The workspace reached its daily image limit | Try again after midnight UTC |
| 503 | `TIME_LIMIT`, `HTTP_INTERNAL` | Processing took too long, or the service had a problem | Retried for you |
| 0 | `NETWORK_ERROR` | No response arrived, or the time limit was reached | Retried for you |
| — | `ABORTED_AFTER_FATAL` | `ProcessMany` stopped before it started this file, because an earlier error affects every file | Fix that error, then process this file again |

All codes: [error reference](https://shrinkee.com/docs/errors).

## Retries and billing

- HTTP 429, HTTP 503, and network errors are retried: up to 2 more times for a single call, and up to 5 more times per file in `ProcessMany`. If the API sends `Retry-After`, the SDK waits that long. `Whoami` is never retried.
- Every call has an `Idempotency-Key`, and its retries reuse it. That's why the same job isn't billed twice.
- The API remembers an `Idempotency-Key` for 7 days. Within that time, repeating a call with the same key, file, and options counts as the same job and isn't billed again. Reusing the key with a different file or different options returns 409.
- Set your own key if your program might repeat the whole job, for example after a restart:

```go
client.Optimize(ctx, file, shrinkee.ProcessOptions{Format: "webp", IdempotencyKey: "product-1042-main"})
```

- You pay only when an image gets smaller, is converted, or is resized. Failed images and returned originals are free.
- `ProcessMany` doesn't start new files after a 401, 402, or 403, or `DAILY_CAP_REACHED`. The remaining files come back with the code `ABORTED_AFTER_FATAL` and aren't billed.

## Limits

| Limit | Value |
| --- | --- |
| File | 50 MiB |
| Dimensions | 33,554,432 pixels in total (about 5800 × 5800), 16,384 pixels per side |
| Processing time | 30 seconds per image |
| `ProcessMany` concurrency | 1 to 16, default 4 |
| Images per workspace | 10,000 per minute, 100,000 per hour, 1,000,000 per day |

iPhone photos of 12 or 24 megapixels fit. A 48-megapixel photo is too large and isn't billed. For a GIF, only the first frame is used. See all [limits](https://shrinkee.com/docs/api/limits).

## Pricing

100 images a month free, no card. After that from 5 USD a month, 2.95 USD per 1,000 images. Prices are graduated. A payment card is needed only for API billing. Details on [shrinkee.com/pricing](https://shrinkee.com/pricing).

## Help

- **Documentation:** [Go](https://shrinkee.com/docs/sdk/go), [API reference](https://shrinkee.com/docs/api), [changelog](https://github.com/kodee-systems/shrinkee-go/blob/main/CHANGELOG.md)
- **Bugs in this SDK:** [open an issue](https://github.com/kodee-systems/shrinkee-go/issues) and include the request ID. Never post your API key.
- **Account and billing:** [support@shrinkee.com](mailto:support@shrinkee.com)
- **Security problems:** follow [SECURITY.md](https://github.com/kodee-systems/shrinkee-go/blob/main/SECURITY.md). Don't report them in a public issue.
- **Contributing:** see [CONTRIBUTING.md](https://github.com/kodee-systems/shrinkee-go/blob/main/CONTRIBUTING.md)

## License

[MIT](https://github.com/kodee-systems/shrinkee-go/blob/main/LICENSE). Shrinkee is developed by [Kodee](https://www.kodeedev.com).

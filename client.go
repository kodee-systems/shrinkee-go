// Package shrinkee is the official Go client for the Shrinkee image API.
// It sends one image per request. [Client.ProcessMany] runs many that way.
package shrinkee

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL = "https://api.shrinkee.com"
	defaultTimeout = 60 * time.Second
	retries        = 2
	retriesOfMany  = 5
	maxConcurrency = 16
)

// Go keeps two idle connections for each host, so a run of many would open new ones all the time.
var sharedTransport = sync.OnceValue(func() http.RoundTripper {
	standard, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	transport := standard.Clone()
	transport.MaxIdleConnsPerHost = maxConcurrency
	return transport
})

// Client calls the Shrinkee API. It is safe for use by several goroutines.
type Client struct {
	// A function, so that printing a client with %+v or %#v never shows the key.
	apiKey        func() string
	baseURL       string
	retries       int
	retriesOfMany int
	httpClient    *http.Client
	timeout       *time.Duration
}

// Option changes a setting of a [Client].
type Option func(*Client) error

// New creates a client. The key is sent as Authorization: Bearer.
// Without options an attempt may take 60 seconds, a call is retried twice and a file of ProcessMany five times.
func New(apiKey string, options ...Option) (*Client, error) {
	key := strings.TrimSpace(apiKey)
	client := &Client{
		apiKey:        func() string { return key },
		baseURL:       defaultBaseURL,
		retries:       retries,
		retriesOfMany: retriesOfMany,
		httpClient:    &http.Client{Timeout: defaultTimeout, Transport: sharedTransport()},
	}
	for _, option := range options {
		if err := option(client); err != nil {
			return nil, err
		}
	}
	client.baseURL = strings.TrimRight(client.baseURL, "/")
	if client.timeout != nil {
		// A copy, because the HTTP client may belong to the caller.
		limited := *client.httpClient
		limited.Timeout = *client.timeout
		client.httpClient = &limited
	}
	return client, nil
}

// WithBaseURL sets the address of the API. The default is https://api.shrinkee.com.
func WithBaseURL(baseURL string) Option {
	return func(client *Client) error {
		if strings.TrimSpace(baseURL) == "" {
			return errors.New("base URL is required")
		}
		client.baseURL = baseURL
		return nil
	}
}

// WithMaxRetries sets the extra attempts after the first, also for each file of ProcessMany. It may be 0.
func WithMaxRetries(maxRetries int) Option {
	return func(client *Client) error {
		if maxRetries < 0 {
			return errors.New("max retries must be an integer >= 0")
		}
		client.retries = maxRetries
		client.retriesOfMany = maxRetries
		return nil
	}
}

// WithHTTPClient uses your own HTTP client, with its time limit and transport.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) error {
		if httpClient == nil {
			return errors.New("http client is required")
		}
		client.httpClient = httpClient
		return nil
	}
}

// WithTimeout sets the time limit of one attempt. An HTTP client of your own is not changed.
func WithTimeout(timeout time.Duration) Option {
	return func(client *Client) error {
		client.timeout = &timeout
		return nil
	}
}

// Process compresses an image or converts it (POST /v1/process).
func (c *Client) Process(ctx context.Context, file File, options ProcessOptions) (*ImageResult, error) {
	job, err := processJob("/v1/process", options)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, job, file, options.IdempotencyKey, c.retries, 0)
}

// Optimize is the same as Process, on POST /v1/optimize.
func (c *Client) Optimize(ctx context.Context, file File, options ProcessOptions) (*ImageResult, error) {
	job, err := processJob("/v1/optimize", options)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, job, file, options.IdempotencyKey, c.retries, 0)
}

// Resize resizes an image and never enlarges it (POST /v1/resize).
func (c *Client) Resize(ctx context.Context, file File, options ResizeOptions) (*ImageResult, error) {
	job, err := resizeJob(options)
	if err != nil {
		return nil, err
	}
	return c.send(ctx, job, file, options.IdempotencyKey, c.retries, 0)
}

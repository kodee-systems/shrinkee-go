package shrinkee

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
)

// Whoami says who the API key belongs to (GET /v1/whoami). It is not retried.
func (c *Client) Whoami(ctx context.Context) (*Whoami, error) {
	if err := c.requireKey(); err != nil {
		return nil, err
	}
	request, err := c.request(ctx, http.MethodGet, "/v1/whoami", nil)
	if err != nil {
		return nil, err
	}
	response, body, err := c.deliver(request)
	if err != nil {
		return nil, err
	}
	var identity *Whoami
	if err := json.Unmarshal(body, &identity); err != nil || identity == nil {
		invalidAnswer := newError(response.StatusCode, "INVALID_RESPONSE", "whoami response was not JSON")
		invalidAnswer.RequestID = response.Header.Get("X-Request-Id")
		return nil, invalidAnswer
	}
	if identity.WorkspaceName == "" {
		identity.WorkspaceName = identity.WorkspaceID
	}
	return identity, nil
}

// send reads the file and posts it, with up to maxRetries extra attempts.
func (c *Client) send(ctx context.Context, job job, file File, key string, maxRetries int, limit int64) (
	*ImageResult, error,
) {
	if err := c.requireKey(); err != nil {
		return nil, err
	}
	key, err := checkedKey(key)
	if err != nil {
		return nil, err
	}
	loaded, err := file.load(limit)
	if err != nil {
		return nil, err
	}
	body, contentType := encodeForm(loaded, job.fields)
	for attempt := 0; ; attempt++ {
		result, err := c.post(ctx, job.path, body, contentType, key)
		if err == nil || attempt >= maxRetries || !isTransient(err) {
			return result, err
		}
		if err := sleep(ctx, delay(err, attempt)); err != nil {
			return nil, err
		}
	}
}

// post makes one attempt to send an image.
func (c *Client) post(ctx context.Context, path string, form []byte, contentType, key string) (*ImageResult, error) {
	request, err := c.request(ctx, http.MethodPost, path, bytes.NewReader(form))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Idempotency-Key", key)
	response, data, err := c.deliver(request)
	if err != nil {
		return nil, err
	}
	mediaType, _, _ := strings.Cut(response.Header.Get("Content-Type"), ";")
	mediaType = strings.TrimSpace(mediaType)
	if mediaType == "" {
		mediaType = "application/octet-stream"
	}
	kept := strings.TrimSpace(response.Header.Get("X-Shrinkee-Result"))
	return &ImageResult{
		Data:         data,
		ContentType:  mediaType,
		RequestID:    response.Header.Get("X-Request-Id"),
		OriginalKept: strings.EqualFold(kept, "original-kept"),
	}, nil
}

func (c *Client) requireKey() error {
	if c.apiKey() == "" {
		return newError(http.StatusUnauthorized, "MISSING_API_KEY", "API key is required")
	}
	return nil
}

func (c *Client) request(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey())
	request.Header.Set("User-Agent", "shrinkee-go/"+Version)
	return request, nil
}

// deliver sends one request and reads the whole answer. A status other than 200 is an error.
func (c *Client) deliver(request *http.Request) (*http.Response, []byte, error) {
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, nil, transportError(request.Context(), err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, nil, transportError(request.Context(), err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, nil, responseError(response, body)
	}
	return response, body, nil
}

// transportError keeps a cancel of the caller a cancel: it is not a failure of the network.
func transportError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return networkError(err)
}

var quoted = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\r", "%0D", "\n", "%0A")

// encodeForm builds the multipart body. It writes to memory, so it cannot fail.
func encodeForm(file loadedFile, fields map[string]string) ([]byte, string) {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, quoted.Replace(file.name)))
	header.Set("Content-Type", "application/octet-stream")
	part, _ := writer.CreatePart(header)
	_, _ = part.Write(file.data)
	for name, value := range fields {
		_ = writer.WriteField(name, value)
	}
	_ = writer.Close()
	return buffer.Bytes(), writer.FormDataContentType()
}

// checkedKey returns the caller's idempotency key after a length check, or a new UUID.
func checkedKey(key string) (string, error) {
	if key == "" {
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			return "", err
		}
		id[6] = id[6]&0x0f | 0x40
		id[8] = id[8]&0x3f | 0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:]), nil
	}
	if len(key) < 8 || len(key) > 128 {
		return "", newError(http.StatusBadRequest, "INVALID_IDEMPOTENCY_KEY", "Idempotency-Key must be 8–128 characters")
	}
	return key, nil
}

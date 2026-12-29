package shrinkee_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

type call struct {
	method string
	path   string
	header http.Header
	body   string
}

// field is the value of one text field of the multipart form.
func (c call) field(name string) string {
	_, rest, found := strings.Cut(c.body, `name="`+name+"\"\r\n\r\n")
	if !found {
		return ""
	}
	value, _, _ := strings.Cut(rest, "\r\n")
	return value
}

type reply struct {
	status int
	header map[string]string
	body   string
}

func imageReply(header ...string) reply {
	made := reply{status: http.StatusOK, header: map[string]string{"Content-Type": "image/webp"}, body: "ok-image"}
	for i := 0; i+1 < len(header); i += 2 {
		made.header[header[i]] = header[i+1]
	}
	return made
}

func errorReply(status int, code string, header ...string) reply {
	made := imageReply(header...)
	made.status = status
	made.header["Content-Type"] = "application/json"
	made.body = `{"error":{"code":"` + code + `","message":"` + code + ` happened","details":{}}}`
	return made
}

// repeated is the same reply count times.
func repeated(count int, answer reply) []reply {
	replies := make([]reply, count)
	for i := range replies {
		replies[i] = answer
	}
	return replies
}

// stub stands in for the API. Requests beyond the scripted replies get an image.
type stub struct {
	url   string
	delay time.Duration

	mu          sync.Mutex
	replies     []reply
	calls       []call
	running     int
	mostRunning int
}

func newStub(t *testing.T, replies ...reply) *stub {
	t.Helper()
	made := &stub{replies: replies}
	server := httptest.NewServer(made)
	t.Cleanup(server.Close)
	made.url = server.URL
	return made
}

func (s *stub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.running++
	s.mostRunning = max(s.mostRunning, s.running)
	s.calls = append(s.calls, call{method: r.Method, path: r.URL.Path, header: r.Header.Clone(), body: string(body)})
	answer := imageReply()
	if len(s.replies) > 0 {
		answer, s.replies = s.replies[0], s.replies[1:]
	}
	s.mu.Unlock()
	select {
	case <-time.After(s.delay):
	case <-r.Context().Done():
	}
	for name, value := range answer.header {
		w.Header().Set(name, value)
	}
	w.WriteHeader(answer.status)
	_, _ = io.WriteString(w, answer.body)
	s.mu.Lock()
	s.running--
	s.mu.Unlock()
}

func (s *stub) made() []call {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]call(nil), s.calls...)
}

func (s *stub) client(t *testing.T, options ...shrinkee.Option) *shrinkee.Client {
	t.Helper()
	options = append([]shrinkee.Option{shrinkee.WithBaseURL(s.url)}, options...)
	client, err := shrinkee.New("test-key", options...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func smallFile() shrinkee.File {
	return shrinkee.File{Bytes: []byte("img")}
}

// collect runs ProcessMany to its end.
func collect(
	t *testing.T, client *shrinkee.Client, options shrinkee.ManyOptions, files ...shrinkee.File,
) []shrinkee.FileResult {
	t.Helper()
	results, err := client.ProcessMany(context.Background(), shrinkee.Slice(files...), options)
	if err != nil {
		t.Fatal(err)
	}
	var all []shrinkee.FileResult
	for result := range results {
		all = append(all, result)
	}
	return all
}

// code is the error code of an API error, or "" for another error.
func code(err error) string {
	if api, ok := err.(*shrinkee.APIError); ok {
		return api.Code
	}
	return ""
}

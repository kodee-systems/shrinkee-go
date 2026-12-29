package shrinkee_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

// countingServer is a server that counts requests and the connections they came over.
type countingServer struct {
	url         string
	requests    atomic.Int32
	connections atomic.Int32
}

func newCountingServer(t *testing.T) *countingServer {
	t.Helper()
	made := &countingServer{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		made.requests.Add(1)
		time.Sleep(5 * time.Millisecond)
		w.Header().Set("Content-Type", "image/webp")
		_, _ = w.Write([]byte("ok-image"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			made.connections.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	made.url = server.URL
	return made
}

func clientOf(t *testing.T, url string) *shrinkee.Client {
	t.Helper()
	client, err := shrinkee.New("test-key", shrinkee.WithBaseURL(url))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func images(count int) shrinkee.Files {
	files := make([]shrinkee.File, count)
	for i := range files {
		files[i] = shrinkee.File{Bytes: []byte("x")}
	}
	return shrinkee.Slice(files...)
}

func TestARunUsesAsManyConnectionsAsItsConcurrency(t *testing.T) {
	server := newCountingServer(t)
	results, err := clientOf(t, server.url).ProcessMany(context.Background(), images(200),
		shrinkee.ManyOptions{Concurrency: 16})
	if err != nil {
		t.Fatal(err)
	}
	for result := range results {
		if !result.OK {
			t.Fatal(result.Err)
		}
	}
	if opened := server.connections.Load(); opened > 20 {
		t.Errorf("%d connections for a concurrency of 16", opened)
	}
}

func TestNoImageStartsWhileTheCallerWorksOnAResult(t *testing.T) {
	server := newCountingServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results, err := clientOf(t, server.url).ProcessMany(ctx, images(100), shrinkee.ManyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	<-results
	time.Sleep(500 * time.Millisecond)
	if sent := server.requests.Load(); sent > 6 {
		t.Errorf("%d requests after one result", sent)
	}
}

func TestAResultIsPrintedWithoutThePicture(t *testing.T) {
	result := shrinkee.ImageResult{Data: make([]byte, 1_000_000), ContentType: "image/webp"}
	file := shrinkee.FileResult{ID: "a.jpg", OK: true, Result: &result}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{result, &result, file} {
			if printed := fmt.Sprintf(verb, value); len(printed) > 400 {
				t.Errorf("%s of %T printed %d characters", verb, value, len(printed))
			}
		}
	}
}

func TestACanceledContextSendsNothing(t *testing.T) {
	server := newCountingServer(t)
	client := clientOf(t, server.url)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := runtime.NumGoroutine()
	_, err := client.Optimize(ctx, shrinkee.File{Bytes: []byte("x")}, shrinkee.ProcessOptions{})
	if err != context.Canceled {
		t.Error(err)
	}
	if _, err := client.Whoami(ctx); err != context.Canceled {
		t.Error(err)
	}
	results, err := client.ProcessMany(ctx, images(20), shrinkee.ManyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for result := range results {
		t.Error("a result after the cancel:", result.ID)
	}
	time.Sleep(200 * time.Millisecond)
	if sent := server.requests.Load(); sent != 0 {
		t.Errorf("%d requests", sent)
	}
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Errorf("goroutines went from %d to %d", before, after)
	}
}

func TestTheTimeLimitCoversTheBodyOfTheAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 10; i++ {
			_, _ = w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
				return
			case <-time.After(300 * time.Millisecond):
			}
		}
	}))
	t.Cleanup(server.Close)
	client, err := shrinkee.New("test-key", shrinkee.WithBaseURL(server.URL),
		shrinkee.WithTimeout(time.Second), shrinkee.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	_, err = client.Optimize(context.Background(), shrinkee.File{Bytes: []byte("x")}, shrinkee.ProcessOptions{})
	if err == nil || time.Since(started) > 2*time.Second {
		t.Errorf("after %s: %v", time.Since(started), err)
	}
}

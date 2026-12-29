package shrinkee_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

// counted is an input of count files and the number of files that were taken from it.
func counted(count int) (shrinkee.Files, *atomic.Int32) {
	taken := &atomic.Int32{}
	return func(yield func(shrinkee.File) bool) {
		for i := 0; i < count; i++ {
			taken.Add(1)
			if !yield(smallFile()) {
				return
			}
		}
	}, taken
}

func TestEveryFileGetsAResultAndOnlySoManyRunAtOnce(t *testing.T) {
	api := newStub(t)
	api.delay = 100 * time.Millisecond
	files := make([]shrinkee.File, 8)
	for i := range files {
		files[i] = smallFile()
	}
	files[7].ID = "last"
	var reported []string
	options := shrinkee.ManyOptions{
		Concurrency: 2,
		// Not guarded by a lock: the calls come one at a time.
		OnResult: func(result shrinkee.FileResult) { reported = append(reported, result.ID) },
	}
	ids := map[string]bool{}
	for _, result := range collect(t, api.client(t), options, files...) {
		if !result.OK {
			t.Fatal(result.Err)
		}
		ids[result.ID] = true
	}
	if len(ids) != 8 || !ids["0"] || !ids["last"] || len(reported) != 8 || api.mostRunning != 2 {
		t.Fatal(ids, reported, api.mostRunning)
	}
}

func TestResizeRunsOnEveryFile(t *testing.T) {
	api := newStub(t)
	collect(t, api.client(t), shrinkee.ManyOptions{Operation: "resize", Width: shrinkee.Int(10)}, smallFile())
	if api.made()[0].path != "/v1/resize" {
		t.Fatal(api.made()[0].path)
	}
}

func TestFilesAreTakenOnlyAsSlotsFreeUp(t *testing.T) {
	api := newStub(t)
	api.delay = 200 * time.Millisecond
	files, taken := counted(100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results, err := api.client(t).ProcessMany(ctx, files, shrinkee.ManyOptions{Concurrency: 2})
	if err != nil {
		t.Fatal(err)
	}
	<-results
	if taken.Load() > 5 {
		t.Fatal(taken.Load())
	}
}

func TestAFatalErrorStopsTheRun(t *testing.T) {
	api := newStub(t, errorReply(http.StatusUnauthorized, "E_AUTH_INVALID_API_KEY"))
	results := collect(t, api.client(t), shrinkee.ManyOptions{Concurrency: 1}, smallFile(), smallFile(), smallFile())
	if len(api.made()) != 1 || len(results) != 3 || results[0].Err.Status != http.StatusUnauthorized {
		t.Fatal(len(api.made()), results)
	}
	skipped := results[2]
	if skipped.ID != "2" || skipped.Err.Code != "ABORTED_AFTER_FATAL" ||
		skipped.Err.Details["code"] != "E_AUTH_INVALID_API_KEY" {
		t.Fatalf("%+v", skipped.Err)
	}
}

func TestACancelEndsTheRunAndReportsNothingMore(t *testing.T) {
	api := newStub(t)
	api.delay = 5 * time.Second
	files, taken := counted(100)
	ctx, cancel := context.WithCancel(context.Background())
	options := shrinkee.ManyOptions{
		Concurrency: 2,
		OnResult:    func(result shrinkee.FileResult) { t.Error("reported after the cancel:", result.Err) },
	}
	results, err := api.client(t).ProcessMany(ctx, files, options)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(200*time.Millisecond, cancel)
	select {
	case result, open := <-results:
		if open {
			t.Fatal("a result after the cancel", result.Err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the run did not end")
	}
	if taken.Load() > 4 {
		t.Fatal(taken.Load())
	}
}

func TestACancelIsSeenWhileTheInputIsSlow(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	files := shrinkee.Files(func(func(shrinkee.File) bool) { <-release })
	ctx, cancel := context.WithCancel(context.Background())
	results, err := newStub(t).client(t).ProcessMany(ctx, files, shrinkee.ManyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case <-results:
	case <-time.After(2 * time.Second):
		t.Fatal("the run did not end")
	}
}

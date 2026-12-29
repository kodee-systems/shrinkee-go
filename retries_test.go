package shrinkee_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func process(ctx context.Context, client *shrinkee.Client) error {
	_, err := client.Process(ctx, smallFile(), shrinkee.ProcessOptions{})
	return err
}

func busy(retryAfter string) reply {
	return errorReply(http.StatusTooManyRequests, "SERVER_BUSY", "Retry-After", retryAfter)
}

func TestARetryWaitsAndRepeatsTheIdempotencyKey(t *testing.T) {
	api := newStub(t, busy("1"))
	started := time.Now()
	if err := process(context.Background(), api.client(t)); err != nil {
		t.Fatal(err)
	}
	calls := api.made()
	if len(calls) != 2 || time.Since(started) < 900*time.Millisecond {
		t.Fatal(len(calls), time.Since(started))
	}
	key := calls[0].header.Get("Idempotency-Key")
	if len(key) != 36 || key != calls[1].header.Get("Idempotency-Key") {
		t.Fatal(key)
	}
}

func TestRetryAfterMayBeAnHTTPDate(t *testing.T) {
	api := newStub(t, busy(time.Now().Add(3*time.Second).UTC().Format(http.TimeFormat)))
	started := time.Now()
	if err := process(context.Background(), api.client(t)); err != nil {
		t.Fatal(err)
	}
	if time.Since(started) < 1500*time.Millisecond {
		t.Fatal(time.Since(started))
	}
}

func TestRetryAfterThatIsNotANumberOrADateIsIgnored(t *testing.T) {
	for _, header := range []string{"inf", "-1", "1.5", "0x1p4", "soon"} {
		api := newStub(t, repeated(3, busy(header))...)
		var failure *shrinkee.APIError
		if err := process(context.Background(), api.client(t)); !errors.As(err, &failure) {
			t.Fatal(header, err)
		}
		if failure.RetryAfter != nil || len(api.made()) != 3 {
			t.Fatal(header, *failure.RetryAfter, len(api.made()))
		}
	}
}

func TestOneImageGetsTwoMoreAttemptsAndAFileOfManyFive(t *testing.T) {
	api := newStub(t, repeated(3, busy("0"))...)
	if err := process(context.Background(), api.client(t)); code(err) != "SERVER_BUSY" || len(api.made()) != 3 {
		t.Fatal(err, len(api.made()))
	}
	api = newStub(t, repeated(6, busy("0"))...)
	results := collect(t, api.client(t), shrinkee.ManyOptions{}, smallFile())
	if results[0].Err.Code != "SERVER_BUSY" || len(api.made()) != 6 {
		t.Fatal(results[0].Err, len(api.made()))
	}
}

func TestMaxRetriesAppliesToBoth(t *testing.T) {
	api := newStub(t, repeated(2, busy("0"))...)
	client := api.client(t, shrinkee.WithMaxRetries(0))
	if err := process(context.Background(), client); err == nil {
		t.Fatal("no error")
	}
	collect(t, client, shrinkee.ManyOptions{}, smallFile())
	if len(api.made()) != 2 {
		t.Fatal(len(api.made()))
	}
}

func TestTheDailyCapIsNotRetried(t *testing.T) {
	api := newStub(t, errorReply(http.StatusTooManyRequests, "DAILY_CAP_REACHED", "Retry-After", "40000"))
	if err := process(context.Background(), api.client(t)); code(err) != "DAILY_CAP_REACHED" || len(api.made()) != 1 {
		t.Fatal(err, len(api.made()))
	}
}

func TestAnAttemptOverTheTimeLimitIsANetworkError(t *testing.T) {
	api := newStub(t)
	api.delay = 500 * time.Millisecond
	client := api.client(t, shrinkee.WithTimeout(100*time.Millisecond), shrinkee.WithMaxRetries(1))
	if err := process(context.Background(), client); code(err) != "NETWORK_ERROR" || len(api.made()) != 2 {
		t.Fatal(err, len(api.made()))
	}
}

func TestACancelStaysACancel(t *testing.T) {
	api := newStub(t)
	api.delay = 5 * time.Second
	for _, maxRetries := range []int{0, 2} {
		client := api.client(t, shrinkee.WithMaxRetries(maxRetries))
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(100*time.Millisecond, cancel)
		if err := process(ctx, client); !errors.Is(err, context.Canceled) || code(err) != "" {
			t.Fatal(maxRetries, err)
		}
		if _, err := client.Whoami(ctx); !errors.Is(err, context.Canceled) || code(err) != "" {
			t.Fatal("whoami", err)
		}
	}
}

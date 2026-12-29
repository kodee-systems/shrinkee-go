package shrinkee_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	shrinkee "github.com/kodee-systems/shrinkee-go"
)

func TestTheErrorOfTheAPIIsPassedOn(t *testing.T) {
	answer := errorReply(http.StatusUnprocessableEntity, "HTTP_INVALID_IMAGE", "X-Request-Id", "req_9")
	answer.body = `{"error":{"code":"HTTP_INVALID_IMAGE","message":"not an image","details":{"reason":"header"}}}`
	api := newStub(t, answer)
	_, err := api.client(t).Process(context.Background(), smallFile(), shrinkee.ProcessOptions{})
	var failure *shrinkee.APIError
	if !errors.As(err, &failure) {
		t.Fatal(err)
	}
	if failure.Status != 422 || failure.Code != "HTTP_INVALID_IMAGE" || failure.Error() != "not an image" ||
		failure.Details["reason"] != "header" || failure.RequestID != "req_9" {
		t.Fatalf("%+v", failure)
	}
}

func TestAnAnswerThatIsNotFromTheAPIIsDescribedByItsWords(t *testing.T) {
	answer := errorReply(http.StatusForbidden, "")
	answer.body = "<h1>Blocked</h1> by the firewall"
	api := newStub(t, answer)
	_, err := api.client(t).Whoami(context.Background())
	if code(err) != "HTTP_ERROR" || err.Error() != "HTTP 403: Blocked by the firewall" {
		t.Fatal(err)
	}
}

func TestWhoamiThatIsNotAnObjectIsAnInvalidResponse(t *testing.T) {
	for _, body := range []string{"not json", "[1]", "null"} {
		answer := imageReply("Content-Type", "application/json")
		answer.body = body
		api := newStub(t, answer)
		if _, err := api.client(t).Whoami(context.Background()); code(err) != "INVALID_RESPONSE" {
			t.Fatal(body, err)
		}
	}
}

func TestNoServerIsANetworkError(t *testing.T) {
	client, err := shrinkee.New("test-key", shrinkee.WithBaseURL("http://127.0.0.1:1"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Whoami(context.Background()); code(err) != "NETWORK_ERROR" {
		t.Fatal(err)
	}
}

func TestAnEmptyKeySendsNothing(t *testing.T) {
	api := newStub(t)
	client, err := shrinkee.New("  ", shrinkee.WithBaseURL(api.url))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Whoami(context.Background()); code(err) != "MISSING_API_KEY" || len(api.made()) != 0 {
		t.Fatal(err)
	}
}

package conveyer

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestUnknownChannel(t *testing.T) {
	c := New(1)

	if err := c.Send("missing", "hello"); err == nil ||
		!strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("unexpected send error: %v", err)
	}

	if _, err := c.Recv("missing"); err == nil ||
		!strings.Contains(err.Error(), "chan not found") {
		t.Fatalf("unexpected recv error: %v", err)
	}
}

func TestSendRecv(t *testing.T) {
	c := New(1)

	c.getOrCreate("test")

	if err := c.Send("test", "hello"); err != nil {
		t.Fatal(err)
	}

	value, err := c.Recv("test")
	if err != nil {
		t.Fatal(err)
	}

	if value != "hello" {
		t.Fatalf("unexpected value: %s", value)
	}
}

func TestRunHandlerError(t *testing.T) {
	c := New(1)

	expectedErr := errors.New("handler failed")

	c.RegisterDecorator(
		func(ctx context.Context, input, output chan string) error {
			return expectedErr
		},
		"input",
		"output",
	)

	err := c.Run(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunCancellation(t *testing.T) {
	c := New(1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := c.Run(ctx); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

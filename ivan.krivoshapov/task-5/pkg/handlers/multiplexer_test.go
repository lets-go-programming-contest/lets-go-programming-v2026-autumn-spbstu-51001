package handlers

import (
	"context"
	"testing"
	"time"
)

func TestMultiplexerContinuesWithOpenInput(t *testing.T) {
	closed := make(chan string)
	close(closed)
	open := make(chan string, 3)
	open <- "skip no multiplexer here"
	open <- "first"
	open <- "second"
	output := make(chan string, 3)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- MultiplexerFunc(ctx, []chan string{closed, open}, output) }()

	for _, want := range []string{"first", "second"} {
		select {
		case got := <-output:
			if got != want {
				t.Fatalf("output = %q; want %q", got, want)
			}
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %q", want)
		}
	}

	close(open)
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("multiplexer did not stop after all inputs closed")
	}
}

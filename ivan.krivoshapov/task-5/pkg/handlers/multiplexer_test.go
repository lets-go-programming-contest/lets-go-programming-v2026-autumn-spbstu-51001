package handlers_test

import (
	"context"
	"testing"
	"time"

	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-5/pkg/handlers"
	"github.com/stretchr/testify/require"
)

func TestMultiplexerContinuesWithOpenInput(t *testing.T) {
	t.Parallel()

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
	go func() { finished <- handlers.MultiplexerFunc(ctx, []chan string{closed, open}, output) }()

	for _, want := range []string{"first", "second"} {
		select {
		case got := <-output:
			require.Equal(t, want, got)
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %q", want)
		}
	}

	close(open)

	select {
	case err := <-finished:
		require.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("multiplexer did not stop after all inputs closed")
	}
}

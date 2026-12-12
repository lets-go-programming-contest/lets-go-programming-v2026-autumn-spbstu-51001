package conveyer_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-5/pkg/conveyer"
	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-5/pkg/handlers"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

var (
	errSendSucceeded = errors.New("send succeeded on a channel with no receiver")
	errUnexpected    = errors.New("unexpected value after shutdown")
)

func TestDecorateAndSeparate(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(4)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	finished := make(chan error, 1)
	go func() { finished <- pipeline.Run(ctx) }()

	for _, value := range []string{"one", "decorated: two", "three", "four"} {
		require.NoError(t, pipeline.Send("input", value))
	}

	for _, want := range []struct{ channel, value string }{
		{"first", "decorated: one"},
		{"first", "decorated: three"},
		{"second", "decorated: two"},
		{"second", "decorated: four"},
	} {
		got, err := pipeline.Recv(want.channel)
		require.NoError(t, err)
		require.Equal(t, want.value, got)
	}

	cancel()
	require.NoError(t, waitForRun(t, finished))
}

func TestHandlerErrorStopsConveyer(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "output")

	stopped := make(chan struct{})

	pipeline.RegisterDecorator(func(ctx context.Context, _, output chan string) error {
		output <- "buffered"

		<-ctx.Done()
		close(stopped)

		return nil
	}, "sibling-input", "sibling-output")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	finished := make(chan error, 1)
	go func() { finished <- pipeline.Run(ctx) }()

	require.NoError(t, pipeline.Send("input", "found no decorator in this string"))
	require.ErrorContains(t, waitForRun(t, finished), "can't be decorated")

	select {
	case <-stopped:
	default:
		t.Fatal("the sibling handler was still running when Run returned")
	}

	for _, want := range []string{"buffered", "undefined"} {
		got, err := pipeline.Recv("sibling-output")
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}

func TestShutdownReleasesChannelClients(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(0)
	running := make(chan struct{})

	pipeline.RegisterDecorator(func(ctx context.Context, _, _ chan string) error {
		close(running)
		<-ctx.Done()

		return nil
	}, "input", "output")

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	finished := make(chan error, 1)
	go func() { finished <- pipeline.Run(ctx) }()

	select {
	case <-running:
	case <-ctx.Done():
		t.Fatal("handler did not start")
	}

	var clients errgroup.Group

	for range 8 {
		clients.Go(func() error {
			if err := pipeline.Send("input", "value"); err == nil {
				return errSendSucceeded
			}

			return nil
		})
		clients.Go(func() error {
			value, err := pipeline.Recv("output")
			if err != nil {
				return fmt.Errorf("receive after shutdown: %w", err)
			}

			if value != "undefined" {
				return fmt.Errorf("%w: %q", errUnexpected, value)
			}

			return nil
		})
	}

	cancel()
	require.NoError(t, waitForRun(t, finished))

	clientsDone := make(chan error, 1)
	go func() { clientsDone <- clients.Wait() }()

	require.NoError(t, waitForRun(t, clientsDone))
}

func TestUnknownChannels(t *testing.T) {
	t.Parallel()

	pipeline := conveyer.New(0)
	require.ErrorContains(t, pipeline.Send("missing", "value"), "chan not found")

	_, err := pipeline.Recv("missing")
	require.ErrorContains(t, err, "chan not found")
}

func waitForRun(t *testing.T, finished <-chan error) error {
	t.Helper()
	select {
	case err := <-finished:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("conveyer did not stop")

		return nil
	}
}

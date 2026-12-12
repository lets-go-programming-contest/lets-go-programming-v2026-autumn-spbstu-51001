package conveyer_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-5/pkg/conveyer"
	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-5/pkg/handlers"
)

func TestDecorateAndSeparate(t *testing.T) {
	pipeline := conveyer.New(4)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- pipeline.Run(ctx) }()

	for _, value := range []string{"one", "decorated: two", "three", "four"} {
		if err := pipeline.Send("input", value); err != nil {
			t.Fatalf("Send(%q): %v", value, err)
		}
	}

	for _, want := range []struct{ channel, value string }{
		{"first", "decorated: one"},
		{"first", "decorated: three"},
		{"second", "decorated: two"},
		{"second", "decorated: four"},
	} {
		got, err := pipeline.Recv(want.channel)
		if got != want.value || err != nil {
			t.Fatalf("Recv(%q) = %q, %v; want %q", want.channel, got, err, want.value)
		}
	}

	cancel()
	if err := waitForRun(t, finished); err != nil {
		t.Fatal(err)
	}
}

func TestHandlerErrorStopsConveyer(t *testing.T) {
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

	if err := pipeline.Send("input", "found no decorator in this string"); err != nil {
		t.Fatal(err)
	}
	if err := waitForRun(t, finished); err == nil || !strings.Contains(err.Error(), "can’t be decorated") {
		t.Fatalf("Run() = %v; want can’t be decorated", err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("the sibling handler was still running when Run returned")
	}
	for _, want := range []string{"buffered", "undefined"} {
		got, err := pipeline.Recv("sibling-output")
		if got != want || err != nil {
			t.Fatalf("Recv after shutdown = %q, %v; want %q", got, err, want)
		}
	}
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

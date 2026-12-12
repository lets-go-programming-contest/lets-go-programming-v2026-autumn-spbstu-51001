package conveyer_test

import (
	"context"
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

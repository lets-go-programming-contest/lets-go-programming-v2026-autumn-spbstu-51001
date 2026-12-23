package main

import (
	"context"
	"fmt"
	"os"

	"github.com/dassrm/task-5/pkg/conveyer"
	"github.com/dassrm/task-5/pkg/handlers"
)

const (
	bufferSize = 10
	wantCount  = 2
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	pipe := conveyer.New(bufferSize)
	pipe.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipe.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipe.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErr := make(chan error, 1)

	go func() { runErr <- pipe.Run(ctx) }()

	for _, msg := range []string{"hello", "no multiplexer", "world"} {
		if err := pipe.Send("input", msg); err != nil {
			return fmt.Errorf("send %q: %w", msg, err)
		}
	}

	for range wantCount {
		value, err := pipe.Recv("output")
		if err != nil {
			return fmt.Errorf("recv: %w", err)
		}

		_, err = fmt.Fprintln(os.Stdout, value)
		if err != nil {
			return fmt.Errorf("print: %w", err)
		}
	}

	cancel()

	if err := <-runErr; err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

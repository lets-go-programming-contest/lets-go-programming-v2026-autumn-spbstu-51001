package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/RBorisov6/task-5/pkg/conveyer"
	"github.com/RBorisov6/task-5/pkg/handlers"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (runError error) {
	pipeline := conveyer.New(0)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)

	go func() {
		done <- pipeline.Run(ctx)
	}()

	defer func() {
		cancel()

		err := <-done
		if runError == nil && err != nil && !errors.Is(err, context.Canceled) {
			runError = fmt.Errorf("run demo pipeline: %w", err)
		}
	}()

	for _, data := range []string{"one", "two", "three"} {
		if err := pipeline.Send("input", data); err != nil {
			return fmt.Errorf("send demo input: %w", err)
		}

		result, err := pipeline.Recv("output")
		if err != nil {
			return fmt.Errorf("receive demo output: %w", err)
		}

		if _, err := fmt.Fprintln(os.Stdout, result); err != nil {
			return fmt.Errorf("write demo output: %w", err)
		}
	}

	return nil
}

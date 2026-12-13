package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/RBorisov6/task-5/pkg/conveyer"
	"github.com/RBorisov6/task-5/pkg/handlers"
)

func main() {
	pipeline := conveyer.New(0)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- pipeline.Run(ctx)
	}()

	for _, data := range []string{"one", "two", "three"} {
		if err := pipeline.Send("input", data); err != nil {
			log.Fatal(err)
		}
		result, err := pipeline.Recv("output")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(result)
	}

	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("no output channels")
)

func receive(ctx context.Context, input chan string) (string, bool) {
	if ctx.Err() != nil {
		return "", false
	}

	select {
	case <-ctx.Done():
		return "", false
	case data, open := <-input:
		return data, open
	}
}

func send(ctx context.Context, output chan string, data string) bool {
	if ctx.Err() != nil {
		return false
	}

	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "

	for {
		data, open := receive(ctx, input)
		if !open {
			return nil
		}

		if strings.Contains(data, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		data, open := receive(ctx, input)
		if !open {
			return nil
		}

		if !send(ctx, outputs[next], data) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		data, open := receive(ctx, input)
		if !open {
			return
		}

		if !strings.Contains(data, "no multiplexer") && !send(ctx, output, data) {
			return
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	workers.Add(len(inputs))

	for _, input := range inputs {
		go func(channel chan string) {
			defer workers.Done()

			forward(ctx, channel, output)
		}(input)
	}

	workers.Wait()

	return nil
}

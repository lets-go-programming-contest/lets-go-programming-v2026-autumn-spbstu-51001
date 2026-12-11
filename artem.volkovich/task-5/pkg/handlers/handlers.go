package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decorated     = "decorated: "
	noDecorator   = "no decorator"
	noMultiplexer = "no multiplexer"
)

var (
	ErrDecor     = errors.New("cannot be decorated")
	ErrNoOutputs = errors.New("empty outputs")
)

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func send(ctx context.Context, output chan<- string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(data, noDecorator) {
			return ErrDecor
		}

		if !strings.HasPrefix(data, decorated) {
			data = decorated + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	for i := 0; ; i = (i + 1) % len(outputs) {
		data, ok := receive(ctx, input)
		if !ok || !send(ctx, outputs[i], data) {
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitg sync.WaitGroup

	for _, input := range inputs {
		waitg.Add(1)

		go func() {
			defer waitg.Done()

			for {
				data, ok := receive(ctx, input)
				if !ok {
					return
				}

				if strings.Contains(data, noMultiplexer) {
					continue
				}

				if !send(ctx, output, data) {
					return
				}
			}
		}()
	}

	waitg.Wait()

	return nil
}

package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func send(ctx context.Context, output chan string, data string) bool {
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
			return ErrCantBeDecorated
		}

		if !strings.HasPrefix(data, decoratorPrefix) {
			data = decoratorPrefix + data
		}

		if !send(ctx, output, data) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	number := 0

	for {
		data, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if !send(ctx, outputs[number%len(outputs)], data) {
			return nil
		}

		number++
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go forward(ctx, input, output, &waitGroup)
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string, waitGroup *sync.WaitGroup) {
	defer waitGroup.Done()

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
}

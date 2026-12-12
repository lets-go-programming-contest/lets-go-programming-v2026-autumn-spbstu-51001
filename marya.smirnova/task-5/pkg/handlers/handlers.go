package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix        = "decorated: "
	noDecoratorSubstring   = "no decorator"
	noMultiplexerSubstring = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoInputs        = errors.New("multiplexer requires at least one input channel")
	ErrNoOutputs       = errors.New("separator requires at least one output channel")
)

func send(ctx context.Context, ch chan string, v string) bool {
	select {
	case ch <- v:
		return true
	case <-ctx.Done():
		return false
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		case v, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(v, noDecoratorSubstring) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(v, decoratorPrefix) {
				v = decoratorPrefix + v
			}

			if !send(ctx, output, v) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return nil

		case v, ok := <-input:
			if !ok {
				return nil
			}

			if !send(ctx, outputs[i%len(outputs)], v) {
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return ErrNoInputs
	}

	var wg sync.WaitGroup

	for _, in := range inputs {
		wg.Add(1)

		go func(in chan string) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case v, ok := <-in:
					if !ok {
						return
					}

					if strings.Contains(v, noMultiplexerSubstring) {
						continue
					}

					if !send(ctx, output, v) {
						return
					}
				}
			}
		}(in)
	}

	wg.Wait()

	return nil
}

package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("separator requires at least one output channel")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("decorator stopped: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return fmt.Errorf("%w: %s", errCannotDecorate, data)
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("decorator stopped: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("separator stopped: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("separator stopped: %w", ctx.Err())
			case outputs[next] <- data:
				next = (next + 1) % len(outputs)
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		if input == nil {
			continue
		}

		workers.Add(1)

		forward := func() {
			defer workers.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-input:
					if !ok {
						return
					}

					if strings.Contains(data, "no multiplexer") {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- data:
					}
				}
			}
		}
		go forward()
	}

	workers.Wait()

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("multiplexer stopped: %w", err)
	}

	return nil
}

package handlers

import (
	"context"
	"errors"
)

var errNoSeparatorOutputs = errors.New("separator requires an output channel")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoSeparatorOutputs
	}

	next := 0

	for ctx.Err() == nil {
		var value string
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
			}

			value = data
		}

		select {
		case <-ctx.Done():
			return nil
		case outputs[next] <- value:
			next = (next + 1) % len(outputs)
		}
	}

	return nil
}

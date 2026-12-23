package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator has no outputs")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open || !send(ctx, outputs[next], value) {
				return nil
			}

			next = (next + 1) % len(outputs)
		}
	}
}

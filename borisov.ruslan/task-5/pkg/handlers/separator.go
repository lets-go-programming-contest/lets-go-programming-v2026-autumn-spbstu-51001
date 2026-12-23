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

	index := 0

	for {
		data, ok := receive(ctx, input)
		if !ok {
			return contextError(ctx)
		}

		if err := send(ctx, outputs[index], data); err != nil {
			return err
		}

		index = (index + 1) % len(outputs)
	}
}

package handlers

import (
	"context"
	"errors"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errors.New("separator has no outputs")
	}

	index := 0
	for {
		data, ok := receive(ctx, input)
		if !ok {
			return ctx.Err()
		}
		if err := send(ctx, outputs[index], data); err != nil {
			return err
		}
		index = (index + 1) % len(outputs)
	}
}

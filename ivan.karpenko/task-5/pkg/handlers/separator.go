package handlers

import (
	"context"
	"errors"
)

var errSeparatorNoOutputs = errors.New("separator has no output channels")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	outputCount := len(outputs)
	if outputCount == 0 {
		return errSeparatorNoOutputs
	}

	index := 0

	for {
		var data string

		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			data = value
		}

		select {
		case <-ctx.Done():
			return nil
		case outputs[index] <- data:
			index = (index + 1) % outputCount
		}
	}
}

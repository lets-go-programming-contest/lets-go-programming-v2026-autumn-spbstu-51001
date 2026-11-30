package handlers

import (
	"context"
	"errors"
	"strings"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "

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

		if strings.Contains(data, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- data:
		}
	}
}

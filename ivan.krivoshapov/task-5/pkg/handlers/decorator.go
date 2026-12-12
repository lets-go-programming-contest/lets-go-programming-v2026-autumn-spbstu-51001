package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratedPrefix = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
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

		if strings.Contains(value, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, decoratedPrefix) {
			value = decoratedPrefix + value
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- value:
		}
	}

	return nil
}

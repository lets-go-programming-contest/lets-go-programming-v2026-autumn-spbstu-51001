package handlers

import (
	"context"
	"errors"
	"strings"
)

const prefix = "decorated: "

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, open := <-input:
			if !open {
				return nil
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
}

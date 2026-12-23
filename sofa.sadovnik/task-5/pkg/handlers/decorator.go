package handlers

import (
	"context"
	"errors"
	"strings"
)

const prefix = "decorated: "

var errDecoration = errors.New("can't be decorated")

func send(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, open := <-input:
			if !open {
				return nil
			}

			if strings.Contains(value, "no decorator") {
				return errDecoration
			}

			if !strings.HasPrefix(value, prefix) {
				value = prefix + value
			}

			if !send(ctx, output, value) {
				return nil
			}
		}
	}
}

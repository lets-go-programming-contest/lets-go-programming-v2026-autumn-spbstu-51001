// Package handlers provides string handlers for conveyer stages.
package handlers

import (
	"context"
	"errors"
	"strings"
)

const decoratedPrefix = "decorated: "

// PrefixDecoratorFunc adds a prefix to strings that have not been decorated.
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
			return errors.New("can’t be decorated")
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

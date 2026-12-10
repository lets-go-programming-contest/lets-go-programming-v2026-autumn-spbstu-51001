package handlers

import (
	"context"
	"errors"
	"strings"
)

const (
	decoratedPrefix      = "decorated: "
	noDecoratorSubstring = "no decorator"
)

var errCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, opened := <-input:
			if !opened {
				return nil
			}

			if strings.Contains(data, noDecoratorSubstring) {
				return errCantBeDecorated
			}

			if !strings.HasPrefix(data, decoratedPrefix) {
				data = decoratedPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}

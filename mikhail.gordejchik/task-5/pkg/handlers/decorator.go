package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	decoratorPrefix = "decorated: "
	noDecoratorMark = "no decorator"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecoratorMark) {
				return fmt.Errorf("%w: %q", errCannotDecorate, data)
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}

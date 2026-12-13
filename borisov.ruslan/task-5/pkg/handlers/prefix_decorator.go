package handlers

import (
	"context"
	"errors"
	"strings"
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "

	for {
		data, ok := receive(ctx, input)
		if !ok {
			return ctx.Err()
		}
		if strings.Contains(data, "no decorator") {
			return errors.New("can't be decorated")
		}
		if !strings.HasPrefix(data, prefix) {
			data = prefix + data
		}
		if err := send(ctx, output, data); err != nil {
			return err
		}
	}
}

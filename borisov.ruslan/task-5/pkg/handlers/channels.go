package handlers

import (
	"context"
	"fmt"
)

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case data, ok := <-input:
		return data, ok
	}
}

func send(ctx context.Context, output chan<- string, data string) error {
	select {
	case <-ctx.Done():
		return contextError(ctx)
	case output <- data:
		return nil
	}
}

func contextError(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("handler context: %w", err)
	}

	return nil
}

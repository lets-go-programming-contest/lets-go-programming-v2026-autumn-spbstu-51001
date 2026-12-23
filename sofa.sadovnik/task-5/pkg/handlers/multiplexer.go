package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	for _, input := range inputs {
		readers.Add(1)

		go func() {
			defer readers.Done()

			mergeInput(ctx, input, output)
		}()
	}

	readers.Wait()

	return nil
}

func mergeInput(ctx context.Context, input, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, open := <-input:
			if !open {
				return
			}

			if strings.Contains(value, "no multiplexer") {
				continue
			}

			if !send(ctx, output, value) {
				return
			}
		}
	}
}

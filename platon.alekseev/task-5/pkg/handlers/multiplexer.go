package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()
			forward(ctx, input, output)
		}()
	}

	workers.Wait()

	return nil
}

func forward(ctx context.Context, input, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, open := <-input:
			if !open {
				return
			}

			if strings.Contains(data, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case output <- data:
			}
		}
	}
}

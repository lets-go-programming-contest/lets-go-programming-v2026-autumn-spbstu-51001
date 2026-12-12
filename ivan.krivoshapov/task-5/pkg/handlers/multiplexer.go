package handlers

import (
	"context"
	"strings"
	"sync"
)

// MultiplexerFunc forwards strings from every input, skipping filtered strings.
func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup
	workers.Add(len(inputs))
	for _, input := range inputs {
		go func() {
			defer workers.Done()
			forwardInput(ctx, input, output)
		}()
	}
	workers.Wait()
	return nil
}

func forwardInput(ctx context.Context, input chan string, output chan string) {
	for ctx.Err() == nil {
		var value string
		select {
		case <-ctx.Done():
			return
		case data, open := <-input:
			if !open {
				return
			}
			value = data
		}

		if strings.Contains(value, "no multiplexer") {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case output <- value:
		}
	}
}

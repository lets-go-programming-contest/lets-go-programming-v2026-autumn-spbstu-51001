package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerMark = "no multiplexer"

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			forward(ctx, input, output)
		}()
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, input chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, noMultiplexerMark) {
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

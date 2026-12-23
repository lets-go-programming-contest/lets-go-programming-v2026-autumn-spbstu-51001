package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	for _, input := range inputs {
		if input == nil {
			continue
		}

		readers.Add(1)

		go func(input chan string) {
			defer readers.Done()

			for {
				data, ok := receive(ctx, input)
				if !ok {
					return
				}

				if strings.Contains(data, "no multiplexer") {
					continue
				}

				if send(ctx, output, data) != nil {
					return
				}
			}
		}(input)
	}

	readers.Wait()

	return contextError(ctx)
}

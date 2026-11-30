package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	workers.Add(len(inputs))

	for _, input := range inputs {
		go func(input <-chan string) {
			defer workers.Done()

			for {
				var data string

				select {
				case <-ctx.Done():
					return
				case value, ok := <-input:
					if !ok {
						return
					}

					data = value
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
		}(input)
	}

	workers.Wait()

	return nil
}

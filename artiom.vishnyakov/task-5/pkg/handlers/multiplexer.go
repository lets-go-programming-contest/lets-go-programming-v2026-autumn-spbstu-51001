package handlers

import (
	"context"
	"strings"
	"sync"
)

const noMultiplexerSubstring = "no multiplexer"

// MultiplexerFunc объединяет данные из нескольких каналов в один.
// Данные с подстрокой "no multiplexer" отбрасываются.
func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var group sync.WaitGroup

	for _, input := range inputs {
		group.Add(1)

		go func(inputCh chan string) {
			defer group.Done()

			forwardData(ctx, inputCh, output)
		}(input)
	}

	group.Wait()

	return nil
}

// forwardData пересылает данные из input в output, отбрасывая отфильтрованные значения.
func forwardData(ctx context.Context, input chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, opened := <-input:
			if !opened {
				return
			}

			if strings.Contains(data, noMultiplexerSubstring) {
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

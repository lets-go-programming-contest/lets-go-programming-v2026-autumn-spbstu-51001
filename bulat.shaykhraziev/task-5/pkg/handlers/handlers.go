package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

const decoratedPrefix = "decorated: "

func send(ctx context.Context, out chan string, val string) bool {
	select {
	case <-ctx.Done():
		return false
	case out <- val:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(val, "no decorator") {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(val, decoratedPrefix) {
				val = decoratedPrefix + val
			}

			if !send(ctx, output, val) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	outLen := len(outputs)
	cnt := 0

	if outLen == 0 {
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			if !send(ctx, outputs[cnt%outLen], val) {
				return nil
			}

			cnt++
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-inputChan:
					if !ok {
						return
					}

					if strings.Contains(val, "no multiplexer") {
						continue
					}

					if !send(ctx, output, val) {
						return
					}
				}
			}
		}()
	}

	waitGroup.Wait()

	return nil
}

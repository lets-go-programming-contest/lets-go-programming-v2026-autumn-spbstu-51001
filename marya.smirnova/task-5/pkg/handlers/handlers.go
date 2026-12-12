package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix        = "decorated: "
	noDecoratorSubstring   = "no decorator"
	noMultiplexerSubstring = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoInputs        = errors.New("multiplexer requires at least one input channel")
	ErrNoOutputs       = errors.New("separator requires at least one output channel")
)

func send(ctx context.Context, outputChannel chan string, value string) bool {
	select {
	case outputChannel <- value:
		return true
	case <-ctx.Done():
		return false
	}
}

func PrefixDecoratorFunc(ctx context.Context, inputChannel chan string, outputChannel chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		case value, opened := <-inputChannel:
			if !opened {
				return nil
			}

			if strings.Contains(value, noDecoratorSubstring) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(value, decoratorPrefix) {
				value = decoratorPrefix + value
			}

			if !send(ctx, outputChannel, value) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, inputChannel chan string, outputChannels []chan string) error {
	if len(outputChannels) == 0 {
		return ErrNoOutputs
	}

	for index := 0; ; index++ {
		select {
		case <-ctx.Done():
			return nil

		case value, opened := <-inputChannel:
			if !opened {
				return nil
			}

			if !send(ctx, outputChannels[index%len(outputChannels)], value) {
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputChannels []chan string, outputChannel chan string) error {
	if len(inputChannels) == 0 {
		return ErrNoInputs
	}

	var waitGroup sync.WaitGroup

	for _, inputChannel := range inputChannels {
		waitGroup.Add(1)

		go func(inputChannel chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case value, opened := <-inputChannel:
					if !opened {
						return
					}

					if strings.Contains(value, noMultiplexerSubstring) {
						continue
					}

					if !send(ctx, outputChannel, value) {
						return
					}
				}
			}
		}(inputChannel)
	}

	waitGroup.Wait()

	return nil
}

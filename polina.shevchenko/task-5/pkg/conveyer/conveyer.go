package conveyer

import (
	"context"
	"sync"
)

type (
	decoratorFunc   = func(ctx context.Context, input chan string, output chan string) error
	multiplexerFunc = func(ctx context.Context, inputs []chan string, output chan string) error
	separatorFunc   = func(ctx context.Context, input chan string, outputs []chan string) error
)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
	}
}

func (conv *Conveyer) getOrCreateChan(name string) chan string {
	channel, ok := conv.channels[name]
	if !ok {
		channel = make(chan string, conv.size)
		conv.channels[name] = channel
	}

	return channel
}

func (conv *Conveyer) getOrCreateChans(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, conv.getOrCreateChan(name))
	}

	return channels
}

func (conv *Conveyer) RegisterDecorator(handler decoratorFunc, input string, output string) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(handler multiplexerFunc, inputs []string, output string) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChans := conv.getOrCreateChans(inputs)
	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (conv *Conveyer) RegisterSeparator(handler separatorFunc, input string, outputs []string) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChans := conv.getOrCreateChans(outputs)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

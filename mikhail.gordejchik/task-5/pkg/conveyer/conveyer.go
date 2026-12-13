package conveyer

import (
	"context"
	"sync"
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

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChan := c.getOrCreateChan(input)
	outputChan := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChans := c.getOrCreateChans(inputs)
	outputChan := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChan := c.getOrCreateChan(input)
	outputChans := c.getOrCreateChans(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) getOrCreateChans(names []string) []chan string {
	channels := make([]chan string, 0, len(names))
	for _, name := range names {
		channels = append(channels, c.getOrCreateChan(name))
	}

	return channels
}

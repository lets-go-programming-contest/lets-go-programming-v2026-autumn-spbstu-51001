package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	errStopped         = errors.New("conveyer stopped")
	errStarted         = errors.New("conveyer already started")
	errChannelNotFound = errors.New("chan not found")
)

type Conveyer struct {
	size     int
	mu       sync.Mutex
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	pipeline := new(Conveyer)
	pipeline.size = size
	pipeline.channels = make(map[string]chan string)
	pipeline.done = make(chan struct{})

	return pipeline
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.register([]string{input}, []string{output},
		func(ctx context.Context, inputs, outputs []chan string) error {
			return handler(ctx, inputs[0], outputs[0])
		})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(inputs, []string{output},
		func(ctx context.Context, inputs, outputs []chan string) error {
			return handler(ctx, inputs, outputs[0])
		})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register([]string{input}, outputs,
		func(ctx context.Context, inputs, outputs []chan string) error {
			return handler(ctx, inputs[0], outputs)
		})
}

func (c *Conveyer) register(
	inputs, outputs []string,
	handler func(context.Context, []chan string, []chan string) error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic("register handler after conveyer start")
	}

	inputChannels := c.channelsFor(inputs)
	outputChannels := c.channelsFor(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannels)
	})
}

func (c *Conveyer) channelsFor(ids []string) []chan string {
	channels := make([]chan string, len(ids))
	for index, id := range ids {
		channel, exists := c.channels[id]
		if !exists {
			channel = make(chan string, c.size)
			c.channels[id] = channel
		}

		channels[index] = channel
	}

	return channels
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errStarted
	}

	c.started = true
	c.mu.Unlock()

	handlerCtx, cancel := context.WithCancel(ctx)
	failures := make(chan error, 1)

	var workers sync.WaitGroup

	workers.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func() {
			defer workers.Done()

			if err := handler(handlerCtx); err != nil {
				select {
				case failures <- err:
				default:
				}
			}
		}()
	}

	var runErr error
	select {
	case runErr = <-failures:
	case <-ctx.Done():
	}

	c.mu.Lock()
	close(c.done)
	c.mu.Unlock()
	cancel()

	workers.Wait()
	c.senders.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return fmt.Errorf("%w: %q", errChannelNotFound, input)
	}

	select {
	case <-c.done:
		c.mu.Unlock()

		return errStopped
	default:
		c.senders.Add(1)
	}

	c.mu.Unlock()

	defer c.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", fmt.Errorf("%w: %q", errChannelNotFound, output)
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}

	return value, nil
}

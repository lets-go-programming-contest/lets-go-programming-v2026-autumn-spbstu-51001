// Package conveyer connects string handlers through named channels.
package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	errStopped = errors.New("conveyer stopped")
	errStarted = errors.New("conveyer already started")
)

// Conveyer stores channels and handlers for one run of the pipeline.
type Conveyer struct {
	size     int
	mu       sync.Mutex
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

// New creates a conveyer with the given capacity for each data channel.
func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

// RegisterDecorator connects a handler with one input and one output.
func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.register([]string{input}, []string{output},
		func(ctx context.Context, inputs, outputs []chan string) error {
			return fn(ctx, inputs[0], outputs[0])
		})
}

// RegisterMultiplexer connects a handler with multiple inputs and one output.
func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.register(inputs, []string{output},
		func(ctx context.Context, inputs, outputs []chan string) error {
			return fn(ctx, inputs, outputs[0])
		})
}

// RegisterSeparator connects a handler with one input and multiple outputs.
func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.register([]string{input}, outputs,
		func(ctx context.Context, inputs, outputs []chan string) error {
			return fn(ctx, inputs[0], outputs)
		})
}

func (c *Conveyer) register(
	inputs, outputs []string,
	fn func(context.Context, []chan string, []chan string) error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		panic("register handler after conveyer start")
	}

	inputChannels := c.channelsFor(inputs)
	outputChannels := c.channelsFor(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, inputChannels, outputChannels)
	})
}

func (c *Conveyer) channelsFor(ids []string) []chan string {
	channels := make([]chan string, len(ids))
	for i, id := range ids {
		channel, exists := c.channels[id]
		if !exists {
			channel = make(chan string, c.size)
			c.channels[id] = channel
		}
		channels[i] = channel
	}
	return channels
}

// Run starts each handler in its own goroutine and waits for cancellation or a handler error.
// Channels are closed after all handlers and pending sends have stopped.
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

	// Closing done under mu prevents new senders from joining while Wait runs.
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

// Send writes a value to the named channel or returns when the conveyer stops.
func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()
	channel, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()
		return fmt.Errorf("chan not found: %q", input)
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

// Recv reads an output value. It returns "undefined" after the channel is drained.
func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", fmt.Errorf("chan not found: %q", output)
	}

	value, open := <-channel
	if !open {
		return undefined, nil
	}
	return value, nil
}

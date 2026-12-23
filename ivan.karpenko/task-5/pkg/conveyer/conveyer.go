package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
	errConveyerStarted = errors.New("conveyer has already run")
)

type Conveyer struct {
	bufferSize int
	channels   map[string]chan string
	handlers   []func(context.Context) error

	mu          sync.Mutex
	started     bool
	stopping    chan struct{}
	activeSends sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		bufferSize:  size,
		channels:    make(map[string]chan string),
		handlers:    nil,
		mu:          sync.Mutex{},
		started:     false,
		stopping:    make(chan struct{}),
		activeSends: sync.WaitGroup{},
	}
}

func (c *Conveyer) ensureChannel(name string) chan string {
	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := make(chan string, c.bufferSize)
	c.channels[name] = ch

	return ch
}

func (c *Conveyer) ensureChannels(names []string) []chan string {
	channels := make([]chan string, len(names))

	for i, name := range names {
		channels[i] = c.ensureChannel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.ensureChannel(input)
	out := c.ensureChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	in := c.ensureChannels(inputs)
	out := c.ensureChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.ensureChannel(input)
	out := c.ensureChannels(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	if _, ok := c.channels[input]; !ok {
		return fmt.Errorf("%w: %q", errChannelNotFound, input)
	}

	c.mu.Lock()

	select {
	case <-c.stopping:
		c.mu.Unlock()

		return errConveyerStopped
	default:
		c.activeSends.Add(1)
	}

	c.mu.Unlock()

	defer c.activeSends.Done()

	ch := c.channels[input]

	select {
	case ch <- data:
		return nil
	case <-c.stopping:
		return errConveyerStopped
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errConveyerStarted
	}

	c.started = true

	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		workers     sync.WaitGroup
		recordError sync.Once
		firstErr    error
	)

	workers.Add(len(c.handlers))

	for _, handler := range c.handlers {
		go func(handler func(context.Context) error) {
			defer workers.Done()

			if err := handler(runCtx); err != nil {
				recordError.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(handler)
	}

	<-runCtx.Done()

	c.mu.Lock()
	close(c.stopping)
	c.mu.Unlock()

	workers.Wait()
	c.activeSends.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	return firstErr
}

func (c *Conveyer) Recv(output string) (string, error) {
	if ch, ok := c.channels[output]; ok {
		if data, ok := <-ch; ok {
			return data, nil
		}

		return undefined, nil
	}

	return "", fmt.Errorf("%w: %q", errChannelNotFound, output)
}

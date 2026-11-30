package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefined = "undefined"

var errConveyerStopped = errors.New("conveyer stopped")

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
		bufferSize: size,
		channels:   make(map[string]chan string),
		stopping:   make(chan struct{}),
	}
}

func (c *Conveyer) ensureChannel(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.bufferSize)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input string, output string) {
	in := c.ensureChannel(input)
	out := c.ensureChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	in := make([]chan string, len(inputs))
	for i, name := range inputs {
		in[i] = c.ensureChannel(name)
	}
	out := c.ensureChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	in := c.ensureChannel(input)
	out := make([]chan string, len(outputs))
	for i, name := range outputs {
		out[i] = c.ensureChannel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {
		return fmt.Errorf("chan not found: %q", input)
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

	select {
	case <-c.stopping:
		return errConveyerStopped
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		return errors.New("conveyer has already run")
	}
	c.started = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup
	var recordError sync.Once
	var firstErr error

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
	ch, ok := c.channels[output]
	if !ok {
		return "", fmt.Errorf("chan not found: %q", output)
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}

	return data, nil
}

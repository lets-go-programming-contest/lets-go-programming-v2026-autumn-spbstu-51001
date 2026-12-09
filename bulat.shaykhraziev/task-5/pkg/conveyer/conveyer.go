package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const undefined = "undefined"

var ErrChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	mu       sync.RWMutex
	chans    map[string]chan string
	handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		chans:    make(map[string]chan string),
		handlers: nil,
	}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	if ch, ok := c.chans[name]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.chans[name] = ch

	return ch
}

func (c *Conveyer) getOrCreateChans(names []string) []chan string {
	chans := make([]chan string, 0, len(names))

	for _, name := range names {
		chans = append(chans, c.getOrCreateChan(name))
	}

	return chans
}

func (c *Conveyer) getChan(name string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	ch, ok := c.chans[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrChanNotFound, name)
	}

	return ch, nil
}

func (c *Conveyer) RegisterDecorator(
	handlerFn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreateChan(input)
	outputChan := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChans := c.getOrCreateChans(inputs)
	outputChan := c.getOrCreateChan(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChan := c.getOrCreateChan(input)
	outputChans := c.getOrCreateChans(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFn(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := c.handlers
	c.mu.RUnlock()

	defer c.closeChans()

	group, groupCtx := errgroup.WithContext(ctx)

	for _, handler := range handlers {
		group.Go(func() error {
			return handler(groupCtx)
		})
	}

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (c *Conveyer) closeChans() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, ch := range c.chans {
		close(ch)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	ch, err := c.getChan(input)
	if err != nil {
		return err
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, err := c.getChan(output)
	if err != nil {
		return "", err
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}

	return data, nil
}

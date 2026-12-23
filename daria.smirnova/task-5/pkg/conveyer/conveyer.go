package conveyer

import (
	"context"
	"errors"
	"sync"
)

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	handlers  []func(ctx context.Context) error
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		handlers:  nil,
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) lookup(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[name]

	return channel, ok
}

func (c *Conveyer) addHandler(handler func(ctx context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, handler)
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inChan, outChan := c.channel(input), c.channel(output)

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inChans := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChans = append(inChans, c.channel(name))
	}

	outChan := c.channel(output)

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inChan := c.channel(input)

	outChans := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChans = append(outChans, c.channel(name))
	}

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inChan, outChans)
	})
}

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrChanClosed   = errors.New("chan closed")
)

const undefined = "undefined"

func (c *Conveyer) Send(input string, data string) (err error) {
	channel, ok := c.lookup(input)
	if !ok {
		return ErrChanNotFound
	}

	defer func() {
		if recover() != nil {
			err = ErrChanClosed
		}
	}()

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.lookup(output)
	if !found {
		return "", ErrChanNotFound
	}

	data, opened := <-channel
	if !opened {
		return undefined, nil
	}

	return data, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.RLock()
	handlers := append([]func(context.Context) error(nil), c.handlers...)
	c.mu.RUnlock()

	errCh := make(chan error, len(handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(handler func(context.Context) error) {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errCh <- err
			}
		}(handler)
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errCh:
	}

	cancel()
	waitGroup.Wait()
	c.closeAll()

	return runErr
}

func (c *Conveyer) closeAll() {
	c.closeOnce.Do(func() {
		c.mu.Lock()
		defer c.mu.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

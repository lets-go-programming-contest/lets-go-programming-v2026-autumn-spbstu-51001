package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

const undefinedData = "undefined"

var (
	errChanNotFound   = errors.New("chan not found")
	errAlreadyStarted = errors.New("conveyer already started")
	errStopped        = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	started  bool
	done     chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		done:     make(chan struct{}),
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

func (c *Conveyer) Run(ctx context.Context) error {
	handlers, err := c.start()
	if err != nil {
		return err
	}

	defer c.stop()

	group, groupCtx := errgroup.WithContext(ctx)

	for _, handler := range handlers {
		group.Go(func() error {
			return handler(groupCtx)
		})
	}

	// Keep the conveyer running until cancellation or an error, even if all handlers are finished.
	group.Go(func() error {
		<-groupCtx.Done()

		return nil
	})

	if err := group.Wait(); err != nil {
		return fmt.Errorf("run handlers: %w", err)
	}

	return nil
}

func (c *Conveyer) start() ([]func(ctx context.Context) error, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.started {
		return nil, errAlreadyStarted
	}

	c.started = true

	return c.handlers, nil
}

func (c *Conveyer) stop() {
	// Unblock pending Send calls first: they hold the read lock.
	close(c.done)

	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	// The read lock is held while sending, so the channel can't be closed at this moment.
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	channel, ok := c.channels[input]
	if !ok {
		return fmt.Errorf("%w: %s", errChanNotFound, input)
	}

	select {
	case <-c.done:
		return errStopped
	default:
	}

	select {
	case <-c.done:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, exists := c.channels[output]
	c.mutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", errChanNotFound, output)
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

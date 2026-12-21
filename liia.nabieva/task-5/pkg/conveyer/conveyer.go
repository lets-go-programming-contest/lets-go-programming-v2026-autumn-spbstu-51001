package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errConveyerStarted = errors.New("conveyer already started")
	errConveyerStopped = errors.New("conveyer stopped")
	errChannelNotFound = errors.New("chan not found")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	stages   []func(context.Context) error
	stop     chan struct{}
	mu       sync.Mutex
	sends    sync.WaitGroup
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		stages:   nil,
		stop:     make(chan struct{}),
		mu:       sync.Mutex{},
		sends:    sync.WaitGroup{},
		started:  false,
	}
}

func (c *Conveyer) channelLocked(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelsLocked(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channelLocked(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in := c.channelLocked(input)
	out := c.channelLocked(output)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in := c.channelsLocked(inputs)
	out := c.channelLocked(output)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	in := c.channelLocked(input)
	out := c.channelsLocked(outputs)
	c.stages = append(c.stages, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errConveyerStarted
	}

	c.started = true
	c.mu.Unlock()

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	failures := make(chan error, len(c.stages))

	var workers sync.WaitGroup

	workers.Add(len(c.stages))

	for _, stage := range c.stages {
		go func(run func(context.Context) error) {
			defer workers.Done()

			if err := run(workerCtx); err != nil && ctx.Err() == nil {
				failures <- err
			}
		}(stage)
	}

	var failure error

	select {
	case <-ctx.Done():
	case failure = <-failures:
	}

	c.mu.Lock()
	close(c.stop)
	c.mu.Unlock()

	cancel()
	workers.Wait()
	c.sends.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	return failure
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return errChannelNotFound
	}

	select {
	case <-c.stop:
		c.mu.Unlock()

		return errConveyerStopped
	default:
	}

	c.sends.Add(1)
	c.mu.Unlock()

	defer c.sends.Done()

	select {
	case <-c.stop:
		return errConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, exists := c.channels[output]
	c.mu.Unlock()

	if !exists {
		return "", errChannelNotFound
	}

	data, open := <-channel
	if !open {
		return "undefined", nil
	}

	return data, nil
}

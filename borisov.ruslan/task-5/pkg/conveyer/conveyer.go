package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const Undefined = "undefined"

var (
	errStopped        = errors.New("conveyer stopped")
	errChannelMissing = errors.New("chan not found")
	errChannelClosed  = errors.New("chan closed")
	errAlreadyStarted = errors.New("conveyer already started")
)

type conveyer interface {
	RegisterDecorator(fn func(context.Context, chan string, chan string) error, input string, output string)
	RegisterMultiplexer(fn func(context.Context, []chan string, chan string) error, inputs []string, output string)
	RegisterSeparator(fn func(context.Context, chan string, []chan string) error, input string, outputs []string)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type Conveyer struct {
	size int

	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool

	done  chan struct{}
	sends sync.WaitGroup
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		done:     make(chan struct{}),
		sends:    sync.WaitGroup{},
	}
}

func (c *Conveyer) Send(input string, data string) (err error) {
	c.mu.RLock()

	channel, exists := c.channels[input]
	if !exists {
		c.mu.RUnlock()

		return fmt.Errorf("%w: %s", errChannelMissing, input)
	}

	select {
	case <-c.done:
		c.mu.RUnlock()

		return errStopped
	default:
		c.sends.Add(1)
	}

	c.mu.RUnlock()
	defer c.sends.Done()

	defer func() {
		if recover() != nil {
			err = fmt.Errorf("%w: %s", errChannelClosed, input)
		}
	}()

	select {
	case <-c.done:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", errChannelMissing, output)
	}

	data, ok := <-channel
	if !ok {
		return Undefined, nil
	}

	return data, nil
}

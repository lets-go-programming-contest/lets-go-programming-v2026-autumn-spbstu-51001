package conveyer

import (
	"context"
	"errors"
	"sync"
)

const UndefinedData = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")

	ErrStopped = errors.New("conveyer is stopped")

	ErrAlreadyStarted = errors.New("conveyer already started")
)

type DecoratorFunc func(ctx context.Context, input chan string, output chan string) error

type MultiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error

type SeparatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

type Conveyer struct {
	mu       sync.RWMutex
	chans    map[string]chan string
	handlers []func(ctx context.Context) error
	done     chan struct{}
	senders  sync.WaitGroup
	size     int
	started  bool
	closed   bool
}

func New(size int) *Conveyer {
	conveyer := new(Conveyer)
	conveyer.size = size
	conveyer.chans = make(map[string]chan string)
	conveyer.done = make(chan struct{})

	return conveyer
}

func (c *Conveyer) RegisterDecorator(
	handler DecoratorFunc,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputCh := c.chanByName(input)
	outputCh := c.chanByName(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputCh, outputCh)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler MultiplexerFunc,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChans := c.chansByName(inputs)
	outputCh := c.chanByName(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputCh)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler SeparatorFunc,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputCh := c.chanByName(input)
	outputChans := c.chansByName(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputCh, outputChans)
	})
}

func (c *Conveyer) chansByName(names []string) []chan string {
	chans := make([]chan string, 0, len(names))

	for _, name := range names {
		chans = append(chans, c.chanByName(name))
	}

	return chans
}

func (c *Conveyer) chanByName(name string) chan string {
	if ch, exists := c.chans[name]; exists {
		return ch
	}

	ch := make(chan string, c.size)
	c.chans[name] = ch

	return ch
}

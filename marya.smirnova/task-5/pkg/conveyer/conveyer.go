package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrChanClosed     = errors.New("chan closed")
	ErrAlreadyStarted = errors.New("conveyer already started")
)

type channel struct {
	ch      chan string
	writers int
	once    sync.Once
}

func (c *channel) close() {
	c.once.Do(func() {
		close(c.ch)
	})
}

type Conveyer struct {
	size     int
	mu       sync.Mutex
	channels map[string]*channel
	handlers []handler
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]*channel),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreate(name string) *channel {
	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := &channel{
		ch: make(chan string, c.size),
	}

	c.channels[name] = ch
	return ch
}

func (c *Conveyer) get(name string) (*channel, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[name]
	return ch, ok
}

func raw(chs []*channel) []chan string {
	res := make([]chan string, len(chs))

	for i, ch := range chs {
		res[i] = ch.ch
	}

	return res
}

type handler struct {
	run     func(ctx context.Context) error
	outputs []*channel
}

func (c *Conveyer) add(outs []*channel, run func(ctx context.Context) error) {
	for _, o := range outs {
		o.writers++
	}

	c.handlers = append(c.handlers, handler{
		run:     run,
		outputs: outs,
	})
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in, out := c.getOrCreate(input), c.getOrCreate(output)

	c.add([]*channel{out}, func(ctx context.Context) error {
		return fn(ctx, in.ch, out.ch)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ins := make([]*channel, len(inputs))

	for i, name := range inputs {
		ins[i] = c.getOrCreate(name)
	}

	out := c.getOrCreate(output)

	c.add([]*channel{out}, func(ctx context.Context) error {
		return fn(ctx, raw(ins), out.ch)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in := c.getOrCreate(input)

	outs := make([]*channel, len(outputs))

	for i, name := range outputs {
		outs[i] = c.getOrCreate(name)
	}

	c.add(outs, func(ctx context.Context) error {
		return fn(ctx, in.ch, raw(outs))
	})
}

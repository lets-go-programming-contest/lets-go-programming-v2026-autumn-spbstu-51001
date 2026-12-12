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

func (c *Conveyer) finish(outs []*channel) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, o := range outs {
		o.writers--

		if o.writers == 0 {
			o.close()
		}
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()
		return ErrAlreadyStarted
	}

	c.started = true
	handlers := append([]handler(nil), c.handlers...)

	c.mu.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(handlers))

	var wg sync.WaitGroup

	for _, h := range handlers {
		wg.Add(1)

		go func(h handler) {
			defer wg.Done()

			err := h.run(ctx)
			c.finish(h.outputs)

			if err != nil {
				errCh <- err
			}
		}(h)
	}

	var result error

	select {
	case <-ctx.Done():
	case result = <-errCh:
	}

	c.mu.Lock()
	close(c.done)
	c.mu.Unlock()

	cancel()

	wg.Wait()
	c.senders.Wait()

	c.mu.Lock()

	for _, ch := range c.channels {
		ch.close()
	}

	c.mu.Unlock()

	return result
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	ch, ok := c.channels[input]

	if !ok {
		c.mu.Unlock()
		return ErrChanNotFound
	}

	select {
	case <-c.done:
		c.mu.Unlock()
		return ErrChanClosed
	default:
		c.senders.Add(1)
	}

	c.mu.Unlock()

	defer c.senders.Done()

	select {
	case ch.ch <- data:
		return nil
	case <-c.done:
		return ErrChanClosed
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.get(output)

	if !ok {
		return "", ErrChanNotFound
	}

	v, ok := <-ch.ch

	if !ok {
		return Undefined, nil
	}

	return v, nil
}

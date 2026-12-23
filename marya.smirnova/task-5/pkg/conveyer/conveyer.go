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
		mu:       sync.Mutex{},
		channels: make(map[string]*channel),
		handlers: nil,
		started:  false,
		done:     make(chan struct{}),
		senders:  sync.WaitGroup{},
	}
}

func (c *Conveyer) getOrCreate(name string) *channel {
	if existingChannel, exists := c.channels[name]; exists {
		return existingChannel
	}

	newChannel := &channel{
		ch:      make(chan string, c.size),
		writers: 0,
		once:    sync.Once{},
	}

	c.channels[name] = newChannel

	return newChannel
}

func (c *Conveyer) get(name string) (*channel, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	foundChannel, exists := c.channels[name]

	return foundChannel, exists
}

func raw(channels []*channel) []chan string {
	result := make([]chan string, len(channels))

	for index, currentChannel := range channels {
		result[index] = currentChannel.ch
	}

	return result
}

type handler struct {
	run     func(ctx context.Context) error
	outputs []*channel
}

func (c *Conveyer) add(outputChannels []*channel, run func(ctx context.Context) error) {
	for _, outputChannel := range outputChannels {
		outputChannel.writers++
	}

	c.handlers = append(c.handlers, handler{
		run:     run,
		outputs: outputChannels,
	})
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel, outputChannel := c.getOrCreate(input), c.getOrCreate(output)

	c.add([]*channel{outputChannel}, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel.ch, outputChannel.ch)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannels := make([]*channel, len(inputs))

	for index, name := range inputs {
		inputChannels[index] = c.getOrCreate(name)
	}

	outputChannel := c.getOrCreate(output)

	c.add([]*channel{outputChannel}, func(ctx context.Context) error {
		return handlerFunc(ctx, raw(inputChannels), outputChannel.ch)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getOrCreate(input)

	outputChannels := make([]*channel, len(outputs))

	for index, name := range outputs {
		outputChannels[index] = c.getOrCreate(name)
	}

	c.add(outputChannels, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel.ch, raw(outputChannels))
	})
}

func (c *Conveyer) finish(outputChannels []*channel) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, outputChannel := range outputChannels {
		outputChannel.writers--

		if outputChannel.writers == 0 {
			outputChannel.close()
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

	errorChannel := make(chan error, len(handlers))

	var handlersWaitGroup sync.WaitGroup

	for _, currentHandler := range handlers {
		handlersWaitGroup.Add(1)

		go func(currentHandler handler) {
			defer handlersWaitGroup.Done()

			err := currentHandler.run(ctx)
			c.finish(currentHandler.outputs)

			if err != nil {
				errorChannel <- err
			}
		}(currentHandler)
	}

	var result error

	select {
	case <-ctx.Done():
	case result = <-errorChannel:
	}

	c.mu.Lock()
	close(c.done)
	c.mu.Unlock()

	cancel()

	handlersWaitGroup.Wait()
	c.senders.Wait()

	c.mu.Lock()

	for _, currentChannel := range c.channels {
		currentChannel.close()
	}

	c.mu.Unlock()

	return result
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	inputChannel, exists := c.channels[input]

	if !exists {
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
	case inputChannel.ch <- data:
		return nil
	case <-c.done:
		return ErrChanClosed
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	outputChannel, exists := c.get(output)

	if !exists {
		return "", ErrChanNotFound
	}

	value, opened := <-outputChannel.ch

	if !opened {
		return Undefined, nil
	}

	return value, nil
}

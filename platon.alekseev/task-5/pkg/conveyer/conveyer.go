package conveyer

import (
	"context"
	"sync"
)

type pipeline struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *pipeline {
	return &pipeline{
		mu:       sync.RWMutex{},
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		done:     make(chan struct{}),
		senders:  sync.WaitGroup{},
	}
}

func (p *pipeline) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		return
	}

	source, target := p.channel(input), p.channel(output)
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handler(ctx, source, target)
	})
}

func (p *pipeline) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		return
	}

	sources, target := p.namedChannels(inputs), p.channel(output)
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handler(ctx, sources, target)
	})
}

func (p *pipeline) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		return
	}

	source, targets := p.channel(input), p.namedChannels(outputs)
	p.handlers = append(p.handlers, func(ctx context.Context) error {
		return handler(ctx, source, targets)
	})
}

func (p *pipeline) channel(name string) chan string {
	channel, exists := p.channels[name]
	if !exists {
		channel = make(chan string, p.size)
		p.channels[name] = channel
	}

	return channel
}

func (p *pipeline) namedChannels(names []string) []chan string {
	channels := make([]chan string, len(names))
	for index, name := range names {
		channels[index] = p.channel(name)
	}

	return channels
}

package conveyer

import (
	"context"
	"sync"
)

type pipeline struct {
	lock        sync.Mutex
	capacity    int
	channels    map[string]chan string
	jobs        []func(context.Context) error
	running     bool
	stopped     bool
	stopSignal  chan struct{}
	activeSends sync.WaitGroup
}

func New(size int) *pipeline {
	return &pipeline{
		lock:        sync.Mutex{},
		jobs:        nil,
		running:     false,
		stopped:     false,
		activeSends: sync.WaitGroup{},
		capacity:    size,
		channels:    make(map[string]chan string),
		stopSignal:  make(chan struct{}),
	}
}

func (p *pipeline) channelsFor(names []string) []chan string {
	result := make([]chan string, len(names))

	for index, name := range names {
		channel, found := p.channels[name]
		if !found {
			channel = make(chan string, p.capacity)
			p.channels[name] = channel
		}

		result[index] = channel
	}

	return result
}

func (p *pipeline) register(
	inputs, outputs []string,
	handler func(context.Context, []chan string, []chan string) error,
) {
	p.lock.Lock()
	defer p.lock.Unlock()

	if p.running {
		return
	}

	in := p.channelsFor(inputs)
	out := p.channelsFor(outputs)
	p.jobs = append(p.jobs, func(ctx context.Context) error {
		return handler(ctx, in, out)
	})
}

func (p *pipeline) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	p.register([]string{input}, []string{output}, func(ctx context.Context, in, out []chan string) error {
		return handler(ctx, in[0], out[0])
	})
}

func (p *pipeline) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	p.register(inputs, []string{output}, func(ctx context.Context, in, out []chan string) error {
		return handler(ctx, in, out[0])
	})
}

func (p *pipeline) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	p.register([]string{input}, outputs, func(ctx context.Context, in, out []chan string) error {
		return handler(ctx, in[0], out)
	})
}

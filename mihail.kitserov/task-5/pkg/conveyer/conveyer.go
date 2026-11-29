package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

type conveyer interface {
	RegisterDecorator(
		fn func(
			ctx context.Context,
			input chan string,
			output chan string,
		) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		fn func(
			ctx context.Context,
			input []chan string,
			output chan string,
		) error,
		input []string,
		output string,
	)
	RegisterSeparator(
		fn func(
			ctx context.Context,
			input chan string,
			output []chan string,
		) error,
		input string,
		output []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type pipeline struct {
	size     int
	channels map[string]chan string
	stages   []func(context.Context) error
	done     chan struct{}
	mu       sync.RWMutex
	started  atomic.Bool
}

func New(size int) *pipeline {
	return &pipeline{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (p *pipeline) getChannel(name string) chan string {
	if ch, ok := p.channels[name]; ok {
		return ch
	}
	p.channels[name] = make(chan string, p.size)
	return p.channels[name]
}

func (p *pipeline) RegisterDecorator(
	fn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	in := p.getChannel(input)
	out := p.getChannel(output)
	stage := func(ctx context.Context) error {
		return fn(ctx, in, out)
	}
	p.stages = append(p.stages, stage)
}

func (p *pipeline) RegisterMultiplexer(
	fn func(
		ctx context.Context,
		input []chan string,
		output chan string,
	) error,
	input []string,
	output string,
) {
	inputs := make([]chan string, len(input))
	for i, name := range input {
		inputs[i] = p.getChannel(name)
	}
	out := p.getChannel(output)
	stage := func(ctx context.Context) error {
		return fn(ctx, inputs, out)
	}
	p.stages = append(p.stages, stage)
}

func (p *pipeline) RegisterSeparator(
	fn func(
		ctx context.Context,
		input chan string,
		output []chan string,
	) error,
	input string,
	output []string,
) {
	in := p.getChannel(input)
	outputs := make([]chan string, len(output))
	for i, name := range output {
		outputs[i] = p.getChannel(name)
	}
	stage := func(ctx context.Context) error {
		return fn(ctx, in, outputs)
	}
	p.stages = append(p.stages, stage)
}

func (p *pipeline) Run(ctx context.Context) error {
	if !p.started.CompareAndSwap(false, true) {
		return fmt.Errorf("conveyer can only run once")
	}

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, len(p.stages))
	var wg sync.WaitGroup
	for _, stage := range p.stages {
		wg.Add(1)
		go func(stage func(context.Context) error) {
			defer wg.Done()
			if err := stage(workerCtx); err != nil {
				errs <- err
			}
		}(stage)
	}
	var runErr error
	select {
	case <-ctx.Done():
	case err := <-errs:
		if !errors.Is(err, ctx.Err()) {
			runErr = err
		}
	}

	close(p.done)
	cancel()
	wg.Wait()

	p.mu.Lock()
	for _, ch := range p.channels {
		close(ch)
	}
	p.mu.Unlock()

	return runErr
}

func (p *pipeline) Recv(output string) (string, error) {
	ch, exists := p.channels[output]
	if !exists {
		return "", fmt.Errorf("chan not found")
	}
	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}

func (p *pipeline) Send(input string, data string) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	ch, exists := p.channels[input]
	if !exists {
		return fmt.Errorf("chan not found")
	}
	select {
	case <-p.done:
		return fmt.Errorf("conveyer stopped")
	default:
	}

	select {
	case ch <- data:
		return nil
	case <-p.done:
		return fmt.Errorf("conveyer stopped")
	}
}

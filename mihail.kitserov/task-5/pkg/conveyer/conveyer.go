package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

var (
	errAlreadyStarted  = errors.New("conveyer can only run once")
	errChannelMissing  = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
)

var _ conveyer = (*pipeline)(nil)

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
		stages:   nil,
		done:     make(chan struct{}),
		mu:       sync.RWMutex{},
		started:  atomic.Bool{},
	}
}

func (p *pipeline) getChannel(name string) chan string {
	if ch, ok := p.channels[name]; ok {
		return ch
	}

	channel := make(chan string, p.size)
	p.channels[name] = channel

	return channel
}

func (p *pipeline) RegisterDecorator(
	handler func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	inputChannel := p.getChannel(input)
	outputChannel := p.getChannel(output)
	stage := func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	}
	p.stages = append(p.stages, stage)
}

func (p *pipeline) RegisterMultiplexer(
	handler func(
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

	outputChannel := p.getChannel(output)
	stage := func(ctx context.Context) error {
		return handler(ctx, inputs, outputChannel)
	}
	p.stages = append(p.stages, stage)
}

func (p *pipeline) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		output []chan string,
	) error,
	input string,
	output []string,
) {
	inputChannel := p.getChannel(input)

	outputs := make([]chan string, len(output))
	for i, name := range output {
		outputs[i] = p.getChannel(name)
	}

	stage := func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputs)
	}
	p.stages = append(p.stages, stage)
}

func (p *pipeline) Run(ctx context.Context) error {
	if !p.started.CompareAndSwap(false, true) {
		return errAlreadyStarted
	}

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errs := make(chan error, len(p.stages))

	var workers sync.WaitGroup

	for _, stage := range p.stages {
		workers.Add(1)

		runStage := func() {
			defer workers.Done()

			if err := stage(workerCtx); err != nil {
				errs <- err
			}
		}
		go runStage()
	}

	var runErr error

	select {
	case <-ctx.Done():
	case err := <-errs:
		// A handler can report the parent's cancellation before this select handles it.
		if !errors.Is(err, ctx.Err()) {
			runErr = err
		}
	}

	close(p.done)
	cancel()
	workers.Wait()

	p.mu.Lock()

	for _, ch := range p.channels {
		close(ch)
	}

	p.mu.Unlock()

	return runErr
}

func (p *pipeline) Recv(output string) (string, error) {
	channel, exists := p.channels[output]
	if !exists {
		return "", errChannelMissing
	}

	data, ok := <-channel
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

func (p *pipeline) Send(input string, data string) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	channel, exists := p.channels[input]
	if !exists {
		return errChannelMissing
	}

	select {
	case <-p.done:
		return errConveyerStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-p.done:
		return errConveyerStopped
	}
}

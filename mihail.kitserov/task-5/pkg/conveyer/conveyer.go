package conveyer

import "context"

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
}

func New(size int) *pipeline {
	return &pipeline{size: size, channels: make(map[string]chan string)}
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

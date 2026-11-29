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
			input []string,
			output string,
		) error,
		input []string,
		output string,
	)
	RegisterSeparator(
		fn func(
			ctx context.Context,
			input string,
			output []string,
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


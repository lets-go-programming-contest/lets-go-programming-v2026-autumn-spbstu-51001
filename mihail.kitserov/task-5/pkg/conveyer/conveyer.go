package conveyer

import "context"

type conveyer interface {
	RegisterDecorator(
		fn func(
			ctx context.Context,
			input chan string,
			output chan string,
		) error,
		input chan string,
		output chan string,
	)
	RegisterMultiplexer(
		fn func(
			ctx context.Context,
			input []chan string,
			output chan string,
		) error,
		input []chan string,
		output chan string,
	)
	RegisterSeparator(
		fn func(
			ctx context.Context,
			input chan string,
			output []chan string,
		) error,
		input chan string,
		output []chan string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

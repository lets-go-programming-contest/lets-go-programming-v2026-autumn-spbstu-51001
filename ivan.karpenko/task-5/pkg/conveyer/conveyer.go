package conveyer

import (
	"context"
	"fmt"
)

const undefined = "undefined"

type Conveyer struct {
	bufferSize int
	channels   map[string]chan string
	handlers   []func(context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		bufferSize: size,
		channels:   make(map[string]chan string),
	}
}

func (c *Conveyer) ensureChannel(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.bufferSize)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input string, output string) {
	in := c.ensureChannel(input)
	out := c.ensureChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	in := make([]chan string, len(inputs))
	for i, name := range inputs {
		in[i] = c.ensureChannel(name)
	}
	out := c.ensureChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	in := c.ensureChannel(input)
	out := make([]chan string, len(outputs))
	for i, name := range outputs {
		out[i] = c.ensureChannel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {
		return fmt.Errorf("chan not found: %q", input)
	}

	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {
		return "", fmt.Errorf("chan not found: %q", output)
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}

	return data, nil
}

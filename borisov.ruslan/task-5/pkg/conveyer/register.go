package conveyer

import "context"

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannel := c.channel(input)
	outputChannel := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannels := c.channelsByName(inputs)
	outputChannel := c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChannel := c.channel(input)
	outputChannels := c.channelsByName(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) channel(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelsByName(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, c.channel(name))
	}

	return channels
}

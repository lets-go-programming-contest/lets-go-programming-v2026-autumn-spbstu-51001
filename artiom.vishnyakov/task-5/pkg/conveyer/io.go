package conveyer

import "fmt"

func (c *Conveyer) Send(input string, data string) error {
	channel, err := c.beginSend(input)
	if err != nil {
		return err
	}

	defer c.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return fmt.Errorf("send to channel %q: %w", input, ErrStopped)
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.chans[output]
	c.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("recv from channel %q: %w", output, ErrChanNotFound)
	}

	data, opened := <-channel
	if !opened {
		return UndefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) beginSend(input string) (chan string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.chans[input]
	if !exists {
		return nil, fmt.Errorf("send to channel %q: %w", input, ErrChanNotFound)
	}

	select {
	case <-c.done:
		return nil, fmt.Errorf("send to channel %q: %w", input, ErrStopped)
	default:
		c.senders.Add(1)

		return channel, nil
	}
}

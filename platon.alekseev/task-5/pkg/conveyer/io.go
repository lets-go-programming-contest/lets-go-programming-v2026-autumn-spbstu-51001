package conveyer

import "errors"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
)

func (p *pipeline) Send(input, data string) error {
	channel, err := p.beginSend(input)
	if err != nil {
		return err
	}
	defer p.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-p.done:
		return errStopped
	}
}

func (p *pipeline) beginSend(input string) (chan string, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	channel, exists := p.channels[input]
	if !exists {
		return nil, errChanNotFound
	}

	select {
	case <-p.done:
		return nil, errStopped
	default:
		p.senders.Add(1)

		return channel, nil
	}
}

func (p *pipeline) Recv(output string) (string, error) {
	p.mu.RLock()
	channel, exists := p.channels[output]
	p.mu.RUnlock()

	if !exists {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return "undefined", nil
	}

	return data, nil
}

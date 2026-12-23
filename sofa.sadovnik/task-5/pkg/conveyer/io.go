package conveyer

import "errors"

var (
	errMissingChannel = errors.New("chan not found")
	errStopped        = errors.New("conveyer stopped")
)

func (p *pipeline) Send(input, data string) error {
	p.lock.Lock()
	channel, found := p.channels[input]

	if !found {
		p.lock.Unlock()

		return errMissingChannel
	}

	if p.stopped {
		p.lock.Unlock()

		return errStopped
	}

	p.activeSends.Add(1)
	p.lock.Unlock()
	defer p.activeSends.Done()

	select {
	case <-p.stopSignal:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (p *pipeline) Recv(output string) (string, error) {
	p.lock.Lock()
	channel, found := p.channels[output]
	p.lock.Unlock()

	if !found {
		return "", errMissingChannel
	}

	value, open := <-channel
	if !open {
		return "undefined", nil
	}

	return value, nil
}

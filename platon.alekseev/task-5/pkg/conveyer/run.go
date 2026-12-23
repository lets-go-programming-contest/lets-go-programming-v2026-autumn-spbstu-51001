package conveyer

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
)

var errAlreadyStarted = errors.New("conveyer already started")

func (p *pipeline) Run(ctx context.Context) error {
	p.mu.Lock()

	if p.started {
		p.mu.Unlock()

		return errAlreadyStarted
	}

	p.started = true
	p.mu.Unlock()

	group, handlerCtx := errgroup.WithContext(ctx)
	for _, handler := range p.handlers {
		group.Go(func() error {
			return handler(handlerCtx)
		})
	}

	err := group.Wait()

	p.stop()

	if err != nil {
		return fmt.Errorf("run conveyer: %w", err)
	}

	return nil
}

func (p *pipeline) stop() {
	p.mu.Lock()
	close(p.done)
	p.mu.Unlock()

	p.senders.Wait()

	p.mu.Lock()
	defer p.mu.Unlock()

	for _, channel := range p.channels {
		close(channel)
	}
}

package conveyer

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"
)

var errStarted = errors.New("conveyer already started")

func (p *pipeline) Run(ctx context.Context) error {
	p.lock.Lock()
	if p.running {
		p.lock.Unlock()

		return errStarted
	}

	p.running = true
	p.lock.Unlock()

	group, workerContext := errgroup.WithContext(ctx)
	for _, job := range p.jobs {
		group.Go(func() error {
			return job(workerContext)
		})
	}

	err := group.Wait()

	p.shutdown()

	if err != nil {
		return fmt.Errorf("pipeline handler: %w", err)
	}

	return nil
}

func (p *pipeline) shutdown() {
	p.lock.Lock()
	p.stopped = true
	close(p.stopSignal)
	p.lock.Unlock()

	p.activeSends.Wait()

	for _, channel := range p.channels {
		close(channel)
	}
}

package conveyer

import (
	"context"
	"fmt"
	"sync"
)

var _ conveyer = (*Conveyer)(nil)

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true

	c.mu.Unlock()

	runCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	var workers sync.WaitGroup

	for _, handler := range c.handlers {
		workers.Add(1)

		go func(handler func(context.Context) error) {
			defer workers.Done()

			if err := handler(runCtx); err != nil {
				cancel(err)
			}
		}(handler)
	}

	<-runCtx.Done()

	c.mu.Lock()
	close(c.done)
	c.mu.Unlock()

	workers.Wait()
	c.sends.Wait()

	for _, channel := range c.channels {
		closeChannel(channel)
	}

	return fmt.Errorf("run conveyer: %w", context.Cause(runCtx))
}

func closeChannel(channel chan string) {
	defer func() {
		if recovered := recover(); recovered != nil && fmt.Sprint(recovered) != "close of closed channel" {
			panic(recovered)
		}
	}()

	close(channel)
}

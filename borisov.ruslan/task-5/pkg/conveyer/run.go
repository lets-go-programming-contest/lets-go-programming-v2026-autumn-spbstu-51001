package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var _ conveyer = (*Conveyer)(nil)

type handlerError struct {
	cause error
}

func (err *handlerError) Error() string {
	return err.cause.Error()
}

func (err *handlerError) Unwrap() error {
	return err.cause
}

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
				cancel(&handlerError{cause: err})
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

	var failure *handlerError

	if errors.As(context.Cause(runCtx), &failure) {
		return fmt.Errorf("run conveyer: %w", failure.cause)
	}

	return nil
}

func closeChannel(channel chan string) {
	defer func() {
		if recovered := recover(); recovered != nil && fmt.Sprint(recovered) != "close of closed channel" {
			panic(recovered)
		}
	}()

	close(channel)
}

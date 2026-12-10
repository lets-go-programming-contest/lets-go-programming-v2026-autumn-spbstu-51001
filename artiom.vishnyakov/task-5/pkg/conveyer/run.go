package conveyer

import (
	"context"
	"sync"
)

// Run запускает обработчики в отдельных горутинах и блокирует вызывающего,
// пока не будет отменён контекст или один из обработчиков не вернёт ошибку.
// Перед возвратом конвейер останавливает обработчики и закрывает все каналы.
func (c *Conveyer) Run(ctx context.Context) error {
	if err := c.beginRun(); err != nil {
		return err
	}

	handlers := c.snapshotHandlers()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(handlers))

	var group sync.WaitGroup

	for _, handler := range handlers {
		group.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer group.Done()

			if err := handler(runCtx); err != nil {
				errCh <- err

				cancel()
			}
		}(handler)
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errCh:
	}

	cancel()
	group.Wait()
	c.stop()

	return runErr
}

// beginRun помечает конвейер запущенным и запрещает повторный запуск.
func (c *Conveyer) beginRun() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return ErrAlreadyStarted
	}

	c.started = true

	return nil
}

// snapshotHandlers возвращает копию обработчиков, зарегистрированных до запуска.
func (c *Conveyer) snapshotHandlers() []func(ctx context.Context) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)

	return handlers
}

// stop останавливает отправку данных и закрывает каналы после завершения отправок.
func (c *Conveyer) stop() {
	c.mu.Lock()

	alreadyClosed := c.closed
	c.closed = true

	if !alreadyClosed {
		close(c.done)
	}

	c.mu.Unlock()

	if alreadyClosed {
		return
	}

	c.senders.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	for _, ch := range c.chans {
		close(ch)
	}
}

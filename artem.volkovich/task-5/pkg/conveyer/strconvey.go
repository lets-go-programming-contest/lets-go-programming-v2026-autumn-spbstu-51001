package strconvey

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrChanNotExist = errors.New("Channel not exist")
	ErrConvDone     = errors.New("StrConv is done working")
	ErrConvRunnng = errors.New("Strconv already running!")
)

const undefined = "undefined"

func New(size int) *StrConvey {
	return &StrConvey{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (conv *StrConvey) getChan(name string) chan string {
	ch, ok := conv.channels[name]
	if !ok {
		ch = make(chan string, conv.size)
		conv.channels[name] = ch
	}

	return ch
}

func (conv *StrConvey) getFewChans(names []string) []chan string {
	result := make([]chan string, len(names))
	
	for i, name := range names {
		result[i] = conv.getChan(name)
	}

	return result
}

func (c *StrConvey) close() {
	close(c.done)

	c.sendMu.Lock()

	c.mu.RLock()

	for _, ch := range c.channels {
		close(ch)
	}

	c.sendMu.Unlock()

	c.mu.RUnlock()
}

func (c *StrConvey) lookup(name string) (chan string, bool) {
	c.mu.RLock()

	defer c.mu.RUnlock()

	ch, ok := c.channels[name]

	return ch, ok
}

func (conv *StrConvey) RegisterDecorator(fn decoFunc, input string, output string) {
	conv.mu.Lock()
	inconv, outconv := conv.getChan(input), conv.getChan(output)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error { return fn(ctx, inconv, outconv) })
}

func (conv *StrConvey) RegisterMultiplexer(fn multiFunc, inputs []string, output string) {
	conv.mu.Lock()

	defer conv.mu.Unlock()

	ins, out := conv.getFewChans(inputs), conv.getChan(output)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (conv *StrConvey) RegisterSeparator(fn sepaFunc, input string, outputs []string) {
	conv.mu.Lock()

	defer conv.mu.Unlock()

	in, outs := conv.getChan(input), conv.getFewChans(outputs)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (conv *StrConvey) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	var fonce sync.Once

	conv.mu.Lock()

	if conv.started {
		conv.mu.Unlock()
		return ErrConvRunnng
	}

	conv.started = true
	
	handlers := conv.handlers
	
	conv.mu.Unlock()

	run, cancel := context.WithCancel(ctx)

	defer cancel()

	var handlerError error

	for _, handler := range handlers {
		wg.Add(1)

		go func() {
			defer wg.Done()

			err := handler(run)
			if err == nil || (run.Err() != nil && errors.Is(err, run.Err())) {
				return
			}

			fonce.Do(func() {
				handlerError = err
				cancel()
			})
		}()
	}

	<-run.Done()

	wg.Wait()

	if handlerError != nil {
		return fmt.Errorf("StrConv error: %w", handlerError)
	}

	conv.close()

	return nil
}

func (conv *StrConvey) Send(input string, data string) error {
	channel, ok := conv.lookup(input)
	if !ok {
		return ErrChanNotExist
	}

	conv.sendMu.RLock()

	select {
	case <-conv.done:
		return ErrConvDone
	default:
	}
	select {
	case channel <- data:
		return nil
	case <-conv.done:
		return ErrConvDone
	}
}

func (c *StrConvey) Recv(output string) (string, error) {
	ch, ok := c.lookup(output)
	if !ok {
		return "", ErrChanNotExist
	}

	data, ok := <-ch
	if !ok {
		return undefined, nil
	}

	return data, nil
}

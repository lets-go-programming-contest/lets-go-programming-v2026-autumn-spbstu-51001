package strconvey

import (
	"context"
	"errors"
	"fmt"
	"sync"
)


var ChanNotExistErr = errors.New("Channel not exist")
var ConvDoneErr = errors.New("StrConv is done working")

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

func (conv *StrConvey) RegisterMultiplexer()

func (conv *StrConvey) RegisterSeparator()

func (conv *StrConvey) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	var fonce sync.Once

	conv.mu.Lock()
	if conv.started {
		conv.mu.Unlock()
		return errors.New("Strconv already running!")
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
		return ChanNotExistErr
	}
	conv.sendMu.RLock()

	select {
	case <-conv.done:
		return ConvDoneErr
	default:
	}
	select {
	case channel <- data:
		return nil
	case <-conv.done:
		return ConvDoneErr
	}
}

func (c *StrConvey) Recv(output string) (string, error) {
	ch, ok := c.lookup(output)
	if !ok {
		return "", ChanNotExistErr
	}
 
	data, ok := <-ch
	if !ok {
		return undefined, nil
	}
 
	return data, nil
}
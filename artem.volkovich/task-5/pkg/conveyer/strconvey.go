package strconvey

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrChanNotExist = errors.New("chan not found")
	ErrConvDone     = errors.New("strConv is done working")
	ErrConvRunnng   = errors.New("strconv already running")
)

const undefined = "undefined"

func New(size int) *StrConvey {
	strconvey := new(StrConvey)
	strconvey.size = size
	strconvey.channels = make(map[string]chan string)
	strconvey.done = make(chan struct{})

	return strconvey
}

func (conv *StrConvey) getChan(name string) chan string {
	channel, okay := conv.channels[name]
	if !okay {
		channel = make(chan string, conv.size)
		conv.channels[name] = channel
	}

	return channel
}

func (conv *StrConvey) getFewChans(names []string) []chan string {
	result := make([]chan string, len(names))

	for i, name := range names {
		result[i] = conv.getChan(name)
	}

	return result
}

func (conv *StrConvey) close() {
	close(conv.done)

	conv.sendMu.Lock()

	conv.mu.RLock()

	for _, ch := range conv.channels {
		close(ch)
	}

	defer conv.sendMu.Unlock()

	defer conv.mu.RUnlock()
}

func (conv *StrConvey) lookup(name string) (chan string, bool) {
	conv.mu.RLock()

	defer conv.mu.RUnlock()

	channel, okay := conv.channels[name]

	return channel, okay
}

func (conv *StrConvey) RegisterDecorator(fun decoFunc, input string, output string) {
	conv.mu.Lock()

	defer conv.mu.Unlock()

	inconv, outconv := conv.getChan(input), conv.getChan(output)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error { return fun(ctx, inconv, outconv) })
}

func (conv *StrConvey) RegisterMultiplexer(fun multiFunc, inputs []string, output string) {
	conv.mu.Lock()

	defer conv.mu.Unlock()

	ins, out := conv.getFewChans(inputs), conv.getChan(output)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return fun(ctx, ins, out)
	})
}

func (conv *StrConvey) RegisterSeparator(fun sepaFunc, input string, outputs []string) {
	conv.mu.Lock()

	defer conv.mu.Unlock()

	in, outs := conv.getChan(input), conv.getFewChans(outputs)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return fun(ctx, in, outs)
	})
}

func (conv *StrConvey) Run(ctx context.Context) error {
	var waitg sync.WaitGroup

	var fonce sync.Once

	conv.mu.Lock()

	defer conv.close()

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
		waitg.Add(1)

		go func() {
			defer waitg.Done()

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

	waitg.Wait()

	if handlerError != nil {
		return fmt.Errorf("StrConv error: %w", handlerError)
	}


	return nil
}

func (conv *StrConvey) Send(input string, data string) error {
	channel, okay := conv.lookup(input)
	if !okay {
		return ErrChanNotExist
	}

	conv.sendMu.RLock()

	defer conv.sendMu.RUnlock()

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

func (conv *StrConvey) Recv(output string) (string, error) {
	channel, okay := conv.lookup(output)
	if !okay {
		return "", ErrChanNotExist
	}

	data, okay := <-channel
	if !okay {
		return undefined, nil
	}

	return data, nil
}

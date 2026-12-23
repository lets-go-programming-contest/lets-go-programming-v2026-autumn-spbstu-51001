package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrConveyerClosed = errors.New("conveyer is closed")
)

type (
	decoratorFunc   = func(ctx context.Context, input chan string, output chan string) error
	multiplexerFunc = func(ctx context.Context, inputs []chan string, output chan string) error
	separatorFunc   = func(ctx context.Context, input chan string, outputs []chan string) error
)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	handlers []func(ctx context.Context) error

	done      chan struct{}
	sendMutex sync.RWMutex
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:      size,
		mutex:     sync.RWMutex{},
		channels:  make(map[string]chan string),
		handlers:  nil,
		done:      make(chan struct{}),
		sendMutex: sync.RWMutex{},
		closeOnce: sync.Once{},
	}
}

func (conv *Conveyer) getOrCreateChan(name string) chan string {
	channel, ok := conv.channels[name]
	if !ok {
		channel = make(chan string, conv.size)
		conv.channels[name] = channel
	}

	return channel
}

func (conv *Conveyer) getOrCreateChans(names []string) []chan string {
	channels := make([]chan string, 0, len(names))

	for _, name := range names {
		channels = append(channels, conv.getOrCreateChan(name))
	}

	return channels
}

func (conv *Conveyer) getChan(name string) (chan string, error) {
	conv.mutex.RLock()
	defer conv.mutex.RUnlock()

	channel, ok := conv.channels[name]
	if !ok {
		return nil, ErrChanNotFound
	}

	return channel, nil
}

func (conv *Conveyer) RegisterDecorator(handler decoratorFunc, input string, output string) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (conv *Conveyer) RegisterMultiplexer(handler multiplexerFunc, inputs []string, output string) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChans := conv.getOrCreateChans(inputs)
	outputChan := conv.getOrCreateChan(output)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (conv *Conveyer) RegisterSeparator(handler separatorFunc, input string, outputs []string) {
	conv.mutex.Lock()
	defer conv.mutex.Unlock()

	inputChan := conv.getOrCreateChan(input)
	outputChans := conv.getOrCreateChans(outputs)

	conv.handlers = append(conv.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (conv *Conveyer) Run(ctx context.Context) error {
	conv.mutex.RLock()
	handlers := conv.handlers
	conv.mutex.RUnlock()

	defer conv.stop()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		once      sync.Once
		firstErr  error
	)

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer waitGroup.Done()

			err := handler(runCtx)
			if err == nil || errors.Is(err, runCtx.Err()) {
				return
			}

			once.Do(func() {
				firstErr = err

				cancel()
			})
		}(handler)
	}

	waitGroup.Wait()

	return firstErr
}

func (conv *Conveyer) stop() {
	conv.closeOnce.Do(conv.closeAll)
}

func (conv *Conveyer) closeAll() {
	close(conv.done)

	conv.sendMutex.Lock()
	defer conv.sendMutex.Unlock()

	conv.mutex.RLock()
	defer conv.mutex.RUnlock()

	for _, channel := range conv.channels {
		close(channel)
	}
}

func (conv *Conveyer) Send(input string, data string) error {
	channel, err := conv.getChan(input)
	if err != nil {
		return err
	}

	conv.sendMutex.RLock()
	defer conv.sendMutex.RUnlock()

	select {
	case <-conv.done:
		return ErrConveyerClosed
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-conv.done:
		return ErrConveyerClosed
	}
}

func (conv *Conveyer) Recv(output string) (string, error) {
	channel, err := conv.getChan(output)
	if err != nil {
		return "", err
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}

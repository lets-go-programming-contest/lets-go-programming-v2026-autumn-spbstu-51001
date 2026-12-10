// Package conveyer реализует конвейер для обработки строковых данных.
package conveyer

import (
	"context"
	"errors"
	"sync"
)

// UndefinedData возвращается из Recv, когда канал закрыт и данных в нём не осталось.
const UndefinedData = "undefined"

var (
	// ErrChanNotFound возвращается при обращении к незарегистрированному каналу.
	ErrChanNotFound = errors.New("chan not found")

	// ErrStopped возвращается при обращении к остановленному конвейеру.
	ErrStopped = errors.New("conveyer is stopped")

	// ErrAlreadyStarted возвращается при повторном запуске конвейера.
	ErrAlreadyStarted = errors.New("conveyer already started")
)

// DecoratorFunc описывает модификатор данных: читает input и пишет результат в output.
type DecoratorFunc func(ctx context.Context, input chan string, output chan string) error

// MultiplexerFunc описывает мультиплексор: объединяет inputs в один output.
type MultiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error

// SeparatorFunc описывает сепаратор: распределяет данные из input по outputs.
type SeparatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

// Conveyer связывает зарегистрированные обработчики через именованные каналы.
type Conveyer struct {
	mu       sync.RWMutex
	chans    map[string]chan string
	handlers []func(ctx context.Context) error
	done     chan struct{}
	senders  sync.WaitGroup
	size     int
	started  bool
	closed   bool
}

// New создаёт конвейер с буфером каналов размера size.
func New(size int) *Conveyer {
	conveyer := new(Conveyer)
	conveyer.size = size
	conveyer.chans = make(map[string]chan string)
	conveyer.done = make(chan struct{})

	return conveyer
}

// RegisterDecorator регистрирует модификатор данных между каналами input и output.
// Отсутствующие каналы создаются автоматически.
func (c *Conveyer) RegisterDecorator(
	handler DecoratorFunc,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputCh := c.chanByName(input)
	outputCh := c.chanByName(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputCh, outputCh)
	})
}

// RegisterMultiplexer регистрирует мультиплексор, объединяющий inputs в output.
// Отсутствующие каналы создаются автоматически.
func (c *Conveyer) RegisterMultiplexer(
	handler MultiplexerFunc,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputChans := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChans = append(inputChans, c.chanByName(name))
	}

	outputCh := c.chanByName(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputCh)
	})
}

// RegisterSeparator регистрирует сепаратор, распределяющий input по outputs.
// Отсутствующие каналы создаются автоматически.
func (c *Conveyer) RegisterSeparator(
	handler SeparatorFunc,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inputCh := c.chanByName(input)

	outputChans := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outputChans = append(outputChans, c.chanByName(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputCh, outputChans)
	})
}

// chanByName возвращает канал с указанным именем, создавая его при необходимости.
// Метод вызывается только при захваченном c.mu.
func (c *Conveyer) chanByName(name string) chan string {
	if ch, exists := c.chans[name]; exists {
		return ch
	}

	ch := make(chan string, c.size)
	c.chans[name] = ch

	return ch
}

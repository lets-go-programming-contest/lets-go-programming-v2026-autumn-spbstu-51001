package conveyer

import (
	"context"
	"sync"
)

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	channels  map[string]chan string
	handlers  []func(ctx context.Context) error
	closeOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		mu:        sync.RWMutex{},
		channels:  make(map[string]chan string),
		handlers:  nil,
		closeOnce: sync.Once{},
	}
}

func (c *Conveyer) channel(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) lookup(name string) (chan string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[name]

	return channel, ok
}

func (c *Conveyer) addHandler(handler func(ctx context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, handler)
}

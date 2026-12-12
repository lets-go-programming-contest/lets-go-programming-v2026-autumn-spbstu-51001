package conveyer

import (
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound   = errors.New("chan not found")
	ErrChanClosed     = errors.New("chan closed")
	ErrAlreadyStarted = errors.New("conveyer already started")
)

type channel struct {
	ch      chan string
	writers int
	once    sync.Once
}

func (c *channel) close() {
	c.once.Do(func() {
		close(c.ch)
	})
}

type Conveyer struct {
	size     int
	mu       sync.Mutex
	channels map[string]*channel
	handlers []handler
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]*channel),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreate(name string) *channel {
	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := &channel{
		ch: make(chan string, c.size),
	}

	c.channels[name] = ch
	return ch
}

func (c *Conveyer) get(name string) (*channel, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.channels[name]
	return ch, ok
}

func raw(chs []*channel) []chan string {
	res := make([]chan string, len(chs))

	for i, ch := range chs {
		res[i] = ch.ch
	}

	return res
}

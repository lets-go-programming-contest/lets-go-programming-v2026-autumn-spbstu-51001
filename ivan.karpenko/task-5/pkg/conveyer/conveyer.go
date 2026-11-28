package conveyer

import "context"

type Conveyer struct {
	bufferSize int
	channels   map[string]chan string
	handlers   []func(context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		bufferSize: size,
		channels:   make(map[string]chan string),
	}
}

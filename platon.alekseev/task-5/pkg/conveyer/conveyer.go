package conveyer

import (
	"context"
	"sync"
)

type pipeline struct {
	mu       sync.RWMutex
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  bool
	done     chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *pipeline {
	return &pipeline{
		mu:       sync.RWMutex{},
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  false,
		done:     make(chan struct{}),
		senders:  sync.WaitGroup{},
	}
}

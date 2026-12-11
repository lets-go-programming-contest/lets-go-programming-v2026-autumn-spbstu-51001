package strconvey

import (
	"context"
	"sync"
)

type decoFunc = func(
	ctx context.Context,
	input chan string,
	output chan string,
) error

type multiFunc = func(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error

type sepaFunc = func(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error


type StrConvey struct {
	size     int
	mu       sync.RWMutex
	channels map[string]chan string
	started  bool
	sendMu   sync.RWMutex
	handlers []func(ctx context.Context) error

	done chan struct{}
}

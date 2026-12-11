package strconvey

import (
	"context"
)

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

func (conv *StrConvey) RegisterDecorator(fn decoFunc, input string, output string) {
	conv.mu.Lock()
	inconv, outconv := conv.getChan(input), conv.getChan(output)
	conv.handlers = append(conv.handlers, func(ctx context.Context) error { return fn(ctx, inconv, outconv) })
}

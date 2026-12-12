package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error

	stopping chan struct{}
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		stopping: make(chan struct{}),
		sendMu:   sync.RWMutex{},
	}
}

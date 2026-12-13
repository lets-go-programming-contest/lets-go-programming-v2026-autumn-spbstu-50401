package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errUnknownChannel = errors.New("chan not found")
	errStarted        = errors.New("conveyer already started")
	errStopped        = errors.New("conveyer stopped")
)

type Handler func(context.Context) error

type Conveyer struct {
	size     int
	chans    map[string]chan string
	handlers []Handler
	mu       sync.Mutex
	started  bool
	stopped  bool
	senders  sync.WaitGroup
	done     chan struct{}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	channel, ok := c.chans[name]
	if !ok {
		channel = make(chan string, c.size)
		c.chans[name] = channel
	}

	return channel
}

func New(size int) *Conveyer {
	conveyer := new(Conveyer)
	conveyer.size = size
	conveyer.chans = make(map[string]chan string)
	conveyer.done = make(chan struct{})

	return conveyer
}

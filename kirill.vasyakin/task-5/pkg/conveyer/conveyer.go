package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errStopped      = errors.New("conveyer stopped")
	errAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error

	started atomic.Bool
	done    chan struct{}
	sendMu  sync.RWMutex
	closed  bool
}

func New(size int) *Conveyer {
	c := new(Conveyer)
	c.size = size
	c.channels = make(map[string]chan string)
	c.done = make(chan struct{})

	return c
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	decorate func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in, out := c.channel(input), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return decorate(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	split func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	in, out := c.channel(input), c.channelList(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return split(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	merge func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	in, out := c.channelList(inputs), c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return merge(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errAlreadyRun
	}

	group, runCtx := errgroup.WithContext(ctx)

	for _, handler := range c.handlers {
		group.Go(func() error {
			return handler(runCtx)
		})
	}

	<-runCtx.Done()
	close(c.done)

	defer c.closeChannels()

	if err := group.Wait(); err != nil {
		return fmt.Errorf("handler: %w", err)
	}

	return nil
}

func (c *Conveyer) closeChannels() {
	// Closing done first unblocks senders that still hold a read lock.
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.closed = true

	for _, ch := range c.channels {
		close(ch)
	}
}

func (c *Conveyer) Send(input, data string) error {
	target, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	if c.closed {
		return errStopped
	}

	select {
	case <-c.done:
		return errStopped
	case target <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	source, found := c.channels[output]
	if !found {
		return "", errChanNotFound
	}

	value, ok := <-source
	if !ok {
		return undefined, nil
	}

	return value, nil
}

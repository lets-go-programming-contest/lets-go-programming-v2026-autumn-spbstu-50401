package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

const undefinedData = "undefined"

var (
	ErrChanNotFound           = errors.New("chan not found")
	ErrConveyerStopped        = errors.New("conveyer stopped")
	ErrConveyerAlreadyStarted = errors.New("conveyer already started")
)

type (
	decoratorFunc   func(context.Context, chan string, chan string) error
	multiplexerFunc func(context.Context, []chan string, chan string) error
	separatorFunc   func(context.Context, chan string, []chan string) error
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  atomic.Bool
	done     chan struct{}
	sendMu   sync.RWMutex
	closed   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]func(context.Context) error, 0),
		started:  atomic.Bool{},
		done:     make(chan struct{}),
		sendMu:   sync.RWMutex{},
		closed:   false,
	}
}

func (c *Conveyer) channel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for index, name := range names {
		channels[index] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	decorate decoratorFunc,
	input, output string,
) {
	in := c.channel(input)
	out := c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return decorate(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	split separatorFunc,
	input string, outputs []string,
) {
	in := c.channel(input)
	out := c.channelList(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return split(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	merge multiplexerFunc,
	inputs []string, output string,
) {
	in := c.channelList(inputs)
	out := c.channel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return merge(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if c.started.Load() {
		return ErrConveyerAlreadyStarted
	}

	c.started.Store(true)

	group, runCtx := errgroup.WithContext(ctx)

	for _, handler := range c.handlers {
		handlerFunc := handler

		group.Go(func() error {
			return handlerFunc(runCtx)
		})
	}

	<-runCtx.Done()
	close(c.done)

	defer c.closeChannels()

	if err := group.Wait(); err != nil {
		return fmt.Errorf("handler error: %w", err)
	}

	return nil
}

func (c *Conveyer) closeChannels() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	c.closed = true
	for _, channel := range c.channels {
		close(channel)
	}
}

func (c *Conveyer) Send(input, data string) error {
	targetChannel, channelExists := c.channels[input]
	if !channelExists {
		return ErrChanNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	if c.closed {
		return ErrConveyerStopped
	}

	select {
	case <-c.done:
		return ErrConveyerStopped
	case targetChannel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	sourceChannel, channelExists := c.channels[output]
	if !channelExists {
		return "", ErrChanNotFound
	}

	value, channelOpen := <-sourceChannel
	if !channelOpen {
		return undefinedData, nil
	}

	return value, nil
}

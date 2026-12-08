package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrAlreadyStarted = errors.New("conveyer already started")
	ErrStopped        = errors.New("conveyer stopped")
	ErrChanNotFound   = errors.New("chan not found")
)

const Undefined = "undefined"

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	stopping chan struct{}
	sendMu   sync.RWMutex
	runMu    sync.Mutex
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		handlers: nil,
		sendMu:   sync.RWMutex{},
		runMu:    sync.Mutex{},
		started:  false,
		size:     size,
		channels: make(map[string]chan string),
		stopping: make(chan struct{}),
	}
}

func (c *Conveyer) channel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) channelList(names []string) []chan string {
	channels := make([]chan string, len(names))
	for i, name := range names {
		channels[i] = c.channel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(fn func(context.Context, chan string, chan string) error, input, output string) {
	in, out := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, out) })
}

func (c *Conveyer) RegisterMultiplexer(fn func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	ins, out := c.channelList(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, ins, out) })
}

func (c *Conveyer) RegisterSeparator(fn func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	in, outs := c.channel(input), c.channelList(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error { return fn(ctx, in, outs) })
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.runMu.Lock()
	if c.started {
		c.runMu.Unlock()

		return ErrAlreadyStarted
	}

	c.started = true
	c.runMu.Unlock()

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan error, len(c.handlers))

	for _, handle := range c.handlers {
		go func(fn func(context.Context) error) { results <- fn(workCtx) }(handle)
	}

	var firstErr error
	for range c.handlers {
		if err := <-results; err != nil && firstErr == nil {
			firstErr = err

			cancel()
		}
	}

	close(c.stopping)
	c.sendMu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.sendMu.Unlock()

	return firstErr
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return fmt.Errorf("%s: %w", input, ErrChanNotFound)
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopping:
		return ErrStopped
	default:
	}
	select {
	case channel <- data:
		return nil
	case <-c.stopping:
		return ErrStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]
	if !exists {
		return "", fmt.Errorf("%s: %w", output, ErrChanNotFound)
	}

	data, ok := <-channel

	if !ok {
		return Undefined, nil
	}

	return data, nil
}

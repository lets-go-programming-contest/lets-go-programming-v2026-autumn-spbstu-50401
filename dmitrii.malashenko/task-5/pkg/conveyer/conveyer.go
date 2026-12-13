package conveyer

import (
	"context"
	"errors"
	"sync"
)

const undefinedData = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer stopped")
)

type (
	decoratorFunc   func(context.Context, chan string, chan string) error
	multiplexerFunc func(context.Context, []chan string, chan string) error
	separatorFunc   func(context.Context, chan string, []chan string) error
)

type Conveyer struct {
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(context.Context) error
	size     int
	ctx      context.Context
	senders  sync.WaitGroup
	workers  sync.WaitGroup
	stopped  bool
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		channels: make(map[string]chan string),
		size:     size,
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	if ch, ok := c.channels[name]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[name] = ch
	return ch
}

func (c *Conveyer) RegisterDecorator(fn decoratorFunc, input, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in := c.getChannel(input)
	out := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn multiplexerFunc, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in := make([]chan string, len(inputs))
	for i, name := range inputs {
		in[i] = c.getChannel(name)
	}

	out := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(fn separatorFunc, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	in := c.getChannel(input)
	out := make([]chan string, len(outputs))

	for i, name := range outputs {
		out[i] = c.getChannel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()
		return errors.New("conveyer already started")
	}

	c.started = true
	ctx, cancel := context.WithCancel(ctx)
	c.ctx = ctx

	handlers := append([]func(context.Context) error(nil), c.handlers...)
	c.mu.Unlock()

	errCh := make(chan error, len(handlers))

	for _, handler := range handlers {
		c.workers.Add(1)

		go func(fn func(context.Context) error) {
			defer c.workers.Done()

			if err := fn(ctx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(handler)
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errCh:
	}

	c.mu.Lock()
	c.stopped = true
	cancel()
	c.mu.Unlock()

	c.senders.Wait()
	c.workers.Wait()

	c.mu.Lock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.Unlock()

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	ch, ok := c.channels[input]
	if !ok {
		c.mu.RUnlock()
		return ErrChanNotFound
	}

	if c.stopped {
		c.mu.RUnlock()
		return ErrConveyerStopped
	}

	started := c.started
	ctx := c.ctx
	c.senders.Add(1)

	c.mu.RUnlock()

	defer c.senders.Done()

	if !started {
		select {
		case ch <- data:
			return nil
		}
	}

	return sendData(ctx, ch, data)
}

func sendData(ctx context.Context, ch chan string, data string) error {
	select {
	case <-ctx.Done():
		return ErrConveyerStopped
	case ch <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	data, ok := <-ch
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errChanNotFound = errors.New("chan not found")

type handlerFunc func(context.Context) error

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []handlerFunc
	mu       sync.RWMutex
	done     chan struct{}
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input, output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	in := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		in = append(in, c.getOrCreate(name))
	}

	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)

	out := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		out = append(out, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	select {
	case <-c.done:
		return errors.New("conveyer stopped")
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, ok := c.channels[output]
	if !ok {
		return "", errChanNotFound
	}

	select {
	case <-c.done:
		return "undefined", nil
	case value, opened := <-channel:
		if !opened {
			return "undefined", nil
		}

		return value, nil
	}
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup

	errorsChan := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		wg.Add(1)

		go func(fn handlerFunc) {
			defer wg.Done()

			if err := fn(runCtx); err != nil {
				select {
				case errorsChan <- err:
				default:
				}
			}
		}(handler)
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errorsChan:
	}

	cancel()
	close(c.done)

	wg.Wait()

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()

	return runErr
}

package conveyer

import (
	"context"
	"errors"
	"sync"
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
	mu       sync.RWMutex
	channels map[string]chan string
	handlers []func(context.Context) error
	size     int
	done     chan struct{}
	senders  sync.WaitGroup
	workers  sync.WaitGroup
	stopped  bool
	started  bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		channels: make(map[string]chan string),
		size:     size,
		done:     make(chan struct{}),
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	if channel, ok := c.channels[name]; ok {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) RegisterDecorator(handler decoratorFunc, input, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getChannel(input)
	outputChannel := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(handler multiplexerFunc, inputs []string, output string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannels := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChannels[i] = c.getChannel(name)
	}

	outputChannel := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(handler separatorFunc, input string, outputs []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	inputChannel := c.getChannel(input)
	outputChannels := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChannels[i] = c.getChannel(name)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started {
		c.mu.Unlock()
		return ErrConveyerAlreadyStarted
	}

	c.started = true
	ctx, cancel := context.WithCancel(ctx)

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
	close(c.done)
	c.mu.Unlock()

	cancel()

	c.senders.Wait()
	c.workers.Wait()

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	channel, ok := c.channels[input]
	if !ok {
		c.mu.RUnlock()

		return ErrChanNotFound
	}

	if c.stopped {
		c.mu.RUnlock()

		return ErrConveyerStopped
	}

	c.senders.Add(1)
	c.mu.RUnlock()

	defer c.senders.Done()

	return sendData(c.done, channel, data)
}

func sendData(done <-chan struct{}, channel chan string, data string) error {
	select {
	case <-done:
		return ErrConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, ok := c.channels[output]
	c.mu.RUnlock()

	if !ok {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

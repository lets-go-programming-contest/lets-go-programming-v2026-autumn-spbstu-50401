package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChanNotFound   = errors.New("chan not found")
	errConveyerClosed = errors.New("conveyer is closed")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	mu       sync.RWMutex
	closed   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		mu:       sync.RWMutex{},
		closed:   false,
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()

	if c.closed {
		c.mu.RUnlock()

		return errConveyerClosed
	}

	channel, exists := c.channels[input]
	c.mu.RUnlock()

	if !exists {
		return errChanNotFound
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.channels[output]
	c.mu.RUnlock()

	if !exists {
		return "", errChanNotFound
	}

	data, open := <-channel
	if !open {
		return "undefined", nil
	}

	return data, nil
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannel := c.getOrCreate(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChannels = append(inputChannels, c.getOrCreate(name))
	}

	outputChannel := c.getOrCreate(output)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outputChannels = append(outputChannels, c.getOrCreate(name))
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := make([]func(ctx context.Context) error, len(c.handlers))
	copy(handlers, c.handlers)
	c.mu.RUnlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(c.handlers))

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errCh <- err

				cancel()
			}
		}(handler)
	}

	done := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
	case <-done:
	}

	waitGroup.Wait()

	c.mu.Lock()
	c.closed = true

	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.Unlock()

	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}

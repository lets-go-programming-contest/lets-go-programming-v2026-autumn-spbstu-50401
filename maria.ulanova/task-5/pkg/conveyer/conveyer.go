package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChanNotFound    = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
)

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
		handlers: make([]handlerFunc, 0),
		mu:       sync.RWMutex{},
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
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannel := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChannels = append(inputChannels, c.getOrCreate(name))
	}

	outputChannel := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannels := make([]chan string, 0, len(outputs))

	for _, name := range outputs {
		outputChannels = append(outputChannels, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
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
		return errConveyerStopped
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

	var waitGroup sync.WaitGroup

	errorsChan := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(handler handlerFunc) {
			defer waitGroup.Done()

			if err := handler(runCtx); err != nil {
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

	waitGroup.Wait()

	c.mu.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.mu.Unlock()

	return runErr
}

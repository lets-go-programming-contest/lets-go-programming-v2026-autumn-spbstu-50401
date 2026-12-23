package conveyer

import (
	"context"
	"errors"
	"sync"
)

const Undefined = "undefined"

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
)

type Conveyer struct {
	size      int
	mu        sync.RWMutex
	chans     map[string]chan string
	handlers  []func(ctx context.Context) error
	done      chan struct{}
	closeOnce sync.Once
	stopped   bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:      size,
		mu:        sync.RWMutex{},
		chans:     make(map[string]chan string),
		handlers:  nil,
		done:      make(chan struct{}),
		closeOnce: sync.Once{},
		stopped:   false,
	}
}

func (c *Conveyer) getOrCreate(channelID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.chans[channelID]
	if !exists {
		channel = make(chan string, c.size)
		c.chans[channelID] = channel
	}

	return channel
}

func (c *Conveyer) addHandler(handler func(ctx context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.handlers = append(c.handlers, handler)
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChannel, outputChannel := c.getOrCreate(input), c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))
	for _, channelID := range inputs {
		inputChannels = append(inputChannels, c.getOrCreate(channelID))
	}

	outputChannel := c.getOrCreate(output)

	c.addHandler(func(ctx context.Context) error {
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
	for _, channelID := range outputs {
		outputChannels = append(outputChannels, c.getOrCreate(channelID))
	}

	c.addHandler(func(ctx context.Context) error {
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

	errCh := make(chan error, len(handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range handlers {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errCh <- err

				cancel()
			}
		}()
	}

	waitGroup.Wait()
	c.closeAll()

	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}

func (c *Conveyer) closeAll() {
	c.closeOnce.Do(func() { close(c.done) })

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.stopped {
		return
	}

	c.stopped = true

	for _, channel := range c.chans {
		close(channel)
	}
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	channel, exists := c.chans[input]
	if !exists {
		return ErrChanNotFound
	}

	if c.stopped {
		return ErrStopped
	}

	select {
	case <-c.done:
		return ErrStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	channel, exists := c.chans[output]
	c.mu.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	data, received := <-channel
	if !received {
		return Undefined, nil
	}

	return data, nil
}

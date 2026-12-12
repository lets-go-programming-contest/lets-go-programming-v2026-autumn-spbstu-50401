package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

const undefined = "undefined"

var (
	errChanNotFound = errors.New("chan not found")
	errClosed       = errors.New("conveyer closed")
	errAlreadyRun   = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	done     chan struct{}
	mutex    sync.RWMutex
	started  atomic.Bool
	closed   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		done:     make(chan struct{}),
		mutex:    sync.RWMutex{},
		started:  atomic.Bool{},
		closed:   false,
	}
}

func (c *Conveyer) getChannel(name string) chan string {
	if c.channels[name] == nil {
		c.channels[name] = make(chan string, c.size)
	}

	return c.channels[name]
}

func (c *Conveyer) getChannels(names []string) []chan string {
	channels := make([]chan string, len(names))

	for i, name := range names {
		channels[i] = c.getChannel(name)
	}

	return channels
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inputChan := c.getChannel(input)
	outputChan := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChans := c.getChannels(inputs)
	outputChan := c.getChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getChannel(input)
	outputChans := c.getChannels(outputs)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}

	c.mutex.RLock()
	defer c.mutex.RUnlock()

	if c.closed {
		return errClosed
	}

	select {
	case <-c.done:
		return errClosed
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, found := c.channels[output]
	if !found {
		return "", errChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefined, nil
	}

	return data, nil
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errAlreadyRun
	}

	runCtx, cancel := context.WithCancel(ctx)
	errChan := make(chan error, len(c.handlers))

	var workers sync.WaitGroup

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := handler(runCtx); err != nil {
				errChan <- err
			}
		}()
	}

	var runErr error

	select {
	case <-ctx.Done():
	case runErr = <-errChan:
	}

	cancel()
	close(c.done)
	workers.Wait()
	c.closeChannels()

	return runErr
}

func (c *Conveyer) closeChannels() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.closed = true

	for _, channel := range c.channels {
		close(channel)
	}
}

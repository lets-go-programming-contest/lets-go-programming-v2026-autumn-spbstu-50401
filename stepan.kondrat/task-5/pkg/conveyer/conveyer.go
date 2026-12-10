package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

const undefinedData = "undefined"

var (
	errChannelNotFound = errors.New("chan not found")
	errConveyerStopped = errors.New("conveyer stopped")
	errAlreadyStarted  = errors.New("conveyer already started")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	started  atomic.Bool
	stopped  chan struct{}
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		started:  atomic.Bool{},
		stopped:  make(chan struct{}),
		sendMu:   sync.RWMutex{},
	}
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	inputChan, outputChan := c.channel(input), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inputChans, outputChan := c.namedChannels(inputs), c.channel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inputChan, outputChans := c.channel(input), c.namedChannels(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if c.started.Swap(true) {
		return errAlreadyStarted
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var workers sync.WaitGroup

	var firstError error

	var reportError sync.Once

	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			err := handler(runCtx)
			if err != nil {
				reportError.Do(func() {
					firstError = err

					cancel()
				})
			}
		}()
	}

	<-runCtx.Done()
	close(c.stopped)
	workers.Wait()

	c.closeChannels()

	return firstError
}

func (c *Conveyer) Send(input, data string) error {
	channel, ok := c.channels[input]
	if !ok {
		return errChannelNotFound
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopped:
		return errConveyerStopped
	default:
	}

	select {
	case <-c.stopped:
		return errConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]
	if !exists {
		return "", errChannelNotFound
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) closeChannels() {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()

	for _, channel := range c.channels {
		close(channel)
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

func (c *Conveyer) namedChannels(names []string) []chan string {
	channels := make([]chan string, 0, len(names))
	for _, name := range names {
		channels = append(channels, c.channel(name))
	}

	return channels
}

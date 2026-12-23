package conveyer

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const undefinedData = "undefined"

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer stopped")
)

type (
	decoratorFunc   = func(ctx context.Context, input, output chan string) error
	multiplexerFunc = func(ctx context.Context, inputs []chan string, output chan string) error
	separatorFunc   = func(ctx context.Context, input chan string, outputs []chan string) error
	runnerFunc      = func(ctx context.Context) error
)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	runners  []runnerFunc
	stopped  chan struct{}
	shutdown sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		runners:  make([]runnerFunc, 0),
		stopped:  make(chan struct{}),
		shutdown: sync.Once{},
	}
}

func (c *Conveyer) RegisterDecorator(handler decoratorFunc, input, output string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChannel := c.obtainChannel(input)
	outputChannel := c.obtainChannel(output)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(handler multiplexerFunc, inputs []string, output string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChannels := c.obtainChannels(inputs)
	outputChannel := c.obtainChannel(output)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(handler separatorFunc, input string, outputs []string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	inputChannel := c.obtainChannel(input)
	outputChannels := c.obtainChannels(outputs)

	c.runners = append(c.runners, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mutex.RLock()
	runners := append([]runnerFunc(nil), c.runners...)
	c.mutex.RUnlock()

	var (
		waitGroup sync.WaitGroup
		errorOnce sync.Once
		firstErr  error
	)

	for _, runner := range runners {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			if err := runner(runCtx); err != nil {
				errorOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}()
	}

	waitGroup.Wait()
	c.stop()

	return firstErr
}

func (c *Conveyer) stop() {
	c.shutdown.Do(func() {
		close(c.stopped)

		c.mutex.Lock()
		defer c.mutex.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) Send(input, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	select {
	case <-c.stopped:
		return ErrConveyerStopped
	default:
	}

	channel, exists := c.channels[input]
	if !exists {
		return fmt.Errorf("%w: %s", ErrChanNotFound, input)
	}

	select {
	case <-c.stopped:
		return ErrConveyerStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, exists := c.channels[output]
	c.mutex.RUnlock()

	if !exists {
		return "", fmt.Errorf("%w: %s", ErrChanNotFound, output)
	}

	data, ok := <-channel
	if !ok {
		return undefinedData, nil
	}

	return data, nil
}

func (c *Conveyer) obtainChannel(name string) chan string {
	if channel, exists := c.channels[name]; exists {
		return channel
	}

	channel := make(chan string, c.size)
	c.channels[name] = channel

	return channel
}

func (c *Conveyer) obtainChannels(names []string) []chan string {
	result := make([]chan string, 0, len(names))

	for _, name := range names {
		result = append(result, c.obtainChannel(name))
	}

	return result
}

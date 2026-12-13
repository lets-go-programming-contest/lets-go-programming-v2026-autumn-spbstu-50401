package conveyer

import (
	"context"
	"sync"
)

type (
	decoratorFunc func(ctx context.Context, input, output chan string) error

	multiplexerFunc func(ctx context.Context, inputs []chan string, output chan string) error

	separatorFunc func(ctx context.Context, input chan string, outputs []chan string) error

	runnerFunc func(ctx context.Context) error
)

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	runners  []runnerFunc
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		runners:  make([]runnerFunc, 0),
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

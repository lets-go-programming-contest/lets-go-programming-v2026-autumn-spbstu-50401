package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrChanNotFound    = errors.New("chan not found")
	ErrConveyerStopped = errors.New("conveyer already stopped")
)

type conveyer interface {
	RegisterDecorator(
		handler func(ctx context.Context, input chan string, output chan string) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		handler func(ctx context.Context, inputs []chan string, output chan string) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handler func(ctx context.Context, input chan string, outputs []chan string) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type Conveyer struct {
	mu       sync.Mutex
	chans    map[string]chan string
	size     int
	handlers []func(ctx context.Context) error
	closed   bool
}

func New(size int) *Conveyer {
	return &Conveyer{
		mu:       sync.Mutex{},
		chans:    make(map[string]chan string),
		size:     size,
		handlers: nil,
		closed:   false,
	}
}

func (c *Conveyer) getOrCreate(chanID string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	channel, exists := c.chans[chanID]
	if !exists {
		channel = make(chan string, c.size)
		c.chans[chanID] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChan := c.getOrCreate(input)

	outputChan := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChans := make([]chan string, 0, len(inputs))

	for _, chanID := range inputs {
		inputChans = append(inputChans, c.getOrCreate(chanID))
	}

	outputChan := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChans, outputChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	inputChan := c.getOrCreate(input)

	outputChans := make([]chan string, 0, len(outputs))

	for _, chanID := range outputs {
		outputChans = append(outputChans, c.getOrCreate(chanID))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

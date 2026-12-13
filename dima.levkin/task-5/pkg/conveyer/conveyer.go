package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errUnknownChannel = errors.New("chan not found")
	errStarted        = errors.New("conveyer already started")
	errStopped        = errors.New("conveyer stopped")
)

type Handler func(context.Context) error

type Conveyer struct {
	size     int
	chans    map[string]chan string
	handlers []Handler
	mu       sync.Mutex
	started  bool
	stopped  bool
	senders  sync.WaitGroup
	done     chan struct{}
}

func (c *Conveyer) getOrCreateChan(name string) chan string {
	channel, ok := c.chans[name]
	if !ok {
		channel = make(chan string, c.size)
		c.chans[name] = channel
	}

	return channel
}

func New(size int) *Conveyer {
	conveyer := new(Conveyer)
	conveyer.size = size
	conveyer.chans = make(map[string]chan string)
	conveyer.done = make(chan struct{})

	return conveyer
}

func (c *Conveyer) RegisterDecorator(
	handler func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inChan := c.getOrCreateChan(input)
	outChan := c.getOrCreateChan(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
	inputs []string,
	output string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	inChans := make([]chan string, len(inputs))
	for i := range inputs {
		inChans[i] = c.getOrCreateChan(inputs[i])
	}

	outChan := c.getOrCreateChan(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChans, outChan)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
	input string,
	outputs []string,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started {
		return
	}

	outChans := make([]chan string, len(outputs))
	for i := range outputs {
		outChans[i] = c.getOrCreateChan(outputs[i])
	}

	inChan := c.getOrCreateChan(input)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inChan, outChans)
	})
}

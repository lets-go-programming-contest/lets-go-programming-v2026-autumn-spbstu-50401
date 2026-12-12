package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChannelNotFound = errors.New("chan not found")
	errAlreadyStarted  = errors.New("conveyer already started")
	errConveyerStopped = errors.New("conveyer stopped")
)

type conveyer interface {
	RegisterDecorator(
		fn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
		input string,
		output string,
	)

	RegisterMultiplexer(
		fn func(
		ctx context.Context,
		inputs []chan string,
		output chan string,
	) error,
		inputs []string,
		output string,
	)

	RegisterSeparator(
		fn func(
		ctx context.Context,
		input chan string,
		outputs []chan string,
	) error,
		input string,
		outputs []string,
	)

	Run(ctx context.Context) error

	Send(input string, data string) error

	Recv(output string) (string, error)
}

type worker struct {
	execute func(context.Context) error
	outputs []string
}

type Conveyer struct {
	size int

	mu sync.RWMutex

	channels map[string]chan string
	workers  []worker

	started bool
	stopped bool
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		workers:  make([]worker, 0),
	}
}

func (c *Conveyer) channelLocked(name string) chan string {
	ch, exists := c.channels[name]
	if exists {
		return ch
	}

	ch = make(chan string, c.size)
	c.channels[name] = ch

	return ch
}

func uniqueNames(names []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(names))

	for _, name := range names {
		if _, exists := seen[name]; exists {
			continue
		}

		seen[name] = struct{}{}
		result = append(result, name)
	}

	return result
}

func (c *Conveyer) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	if fn == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started || c.stopped {
		return
	}

	source := c.channelLocked(input)
	destination := c.channelLocked(output)

	task := worker{
		execute: func(ctx context.Context) error {
			return fn(ctx, source, destination)
		},
		outputs: []string{output},
	}

	c.workers = append(c.workers, task)
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	if fn == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started || c.stopped {
		return
	}

	sources := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		sources = append(sources, c.channelLocked(name))
	}

	destination := c.channelLocked(output)

	task := worker{
		execute: func(ctx context.Context) error {
			return fn(ctx, sources, destination)
		},
		outputs: []string{output},
	}

	c.workers = append(c.workers, task)
}

func (c *Conveyer) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	if fn == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.started || c.stopped {
		return
	}

	source := c.channelLocked(input)

	destinations := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		destinations = append(destinations, c.channelLocked(name))
	}

	task := worker{
		execute: func(ctx context.Context) error {
			return fn(ctx, source, destinations)
		},
		outputs: uniqueNames(outputs),
	}

	c.workers = append(c.workers, task)
}
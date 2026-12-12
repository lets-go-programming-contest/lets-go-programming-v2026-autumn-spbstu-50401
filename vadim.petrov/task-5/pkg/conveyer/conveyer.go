package conveyer

import (
	"context"
	"sync"
)

type conveyer interface {
	RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input string, output string)
	RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string)
	RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string)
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
		chans: make(map[string]chan string),
		size:  size,
	}
}

func (c *Conveyer) getOrCreate(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	ch, ok := c.chans[id]
	if !ok {
		ch = make(chan string, c.size)
		c.chans[id] = ch
	}
	return ch
}

func (c *Conveyer) RegisterDecorator(fn func(ctx context.Context, input chan string, output chan string) error, input string, output string) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(fn func(ctx context.Context, inputs []chan string, output chan string) error, inputs []string, output string) {
	ins := make([]chan string, 0, len(inputs))
	for _, id := range inputs {
		ins = append(ins, c.getOrCreate(id))
	}
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(fn func(ctx context.Context, input chan string, outputs []chan string) error, input string, outputs []string) {
	in := c.getOrCreate(input)
	outs := make([]chan string, 0, len(outputs))
	for _, id := range outputs {
		outs = append(outs, c.getOrCreate(id))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

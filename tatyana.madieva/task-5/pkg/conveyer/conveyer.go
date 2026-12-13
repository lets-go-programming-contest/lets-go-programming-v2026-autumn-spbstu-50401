package conveyer

import (
	"context"
	"errors"
	"sync"
)

var errChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}
	return ch
}

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}
	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {
		return "", errChanNotFound
	}
	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}

func (c *Conveyer) RegisterDecorator(
	fn func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	in := c.getOrCreate(input)
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	ins := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		ins = append(ins, c.getOrCreate(name))
	}
	out := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, ins, out)
	})
}

func (c *Conveyer) RegisterSeparator(
	fn func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	in := c.getOrCreate(input)
	outs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outs = append(outs, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, outs)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	errCh := make(chan error, len(c.handlers))

	for _, h := range c.handlers {
		wg.Add(1)
		go func(h func(ctx context.Context) error) {
			defer wg.Done()
			if err := h(ctx); err != nil {
				errCh <- err
				cancel()
			}
		}(h)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
	case <-done:
	}

	wg.Wait()

	for _, ch := range c.channels {
		close(ch)
	}

	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}

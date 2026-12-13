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
		handlers: nil,
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	ch, exists := c.channels[name]
	if !exists {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}

	return ch
}

func (c *Conveyer) Send(input string, data string) error {
	ch, exists := c.channels[input]
	if !exists {
		return errChanNotFound
	}

	ch <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, exists := c.channels[output]
	if !exists {
		return "", errChanNotFound
	}

	data, open := <-ch
	if !open {
		return "undefined", nil
	}

	return data, nil
}

func (c *Conveyer) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChannel := c.getOrCreate(input)
	outputChannel := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChannels := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChannels = append(inputChannels, c.getOrCreate(name))
	}

	outputChannel := c.getOrCreate(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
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

	for _, name := range outputs {
		outputChannels = append(outputChannels, c.getOrCreate(name))
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handlerFunc(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var waitGroup sync.WaitGroup

	errCh := make(chan error, len(c.handlers))

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := handler(ctx); err != nil {
				errCh <- err
				cancel()
			}
		}(handler)
	}

	done := make(chan struct{})
	go func() {
		waitGroup.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
	case <-done:
	}

	waitGroup.Wait()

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

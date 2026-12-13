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

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errStarted
	}

	c.started = true
	c.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	errChan := make(chan error, len(c.handlers))

	var workers sync.WaitGroup
	for _, handler := range c.handlers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			err := handler(runCtx)
			if err != nil {
				errChan <- err
			}
		}()
	}

	var err error
	select {
	case <-ctx.Done():
	case err = <-errChan:
	}

	cancel()
	c.mu.Lock()
	c.stopped = true
	close(c.done)
	c.mu.Unlock()

	workers.Wait()
	c.senders.Wait()

	for _, channel := range c.chans {
		close(channel)
	}

	return err
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	channel, ok := c.chans[input]
	if !ok {
		c.mu.Unlock()

		return errUnknownChannel
	}

	if c.stopped {
		c.mu.Unlock()

		return errStopped
	}

	// Shutdown bars new senders before waiting for pending sends.
	c.senders.Add(1)
	c.mu.Unlock()
	defer c.senders.Done()

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return errStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	channel, open := c.chans[output]
	c.mu.Unlock()

	if !open {
		return "", errUnknownChannel
	}

	data, open := <-channel
	if !open {
		return "undefined", nil
	}

	return data, nil
}

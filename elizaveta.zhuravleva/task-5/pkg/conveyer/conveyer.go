package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errChannelNotFound = errors.New("chan not found")
	errAlreadyStarted  = errors.New("conveyer already started")
	errStopped         = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	workers  []func(context.Context) error

	mu       sync.Mutex
	started  bool
	stopping chan struct{}
	senders  sync.WaitGroup
}

func New(size int) *Conveyer {
	c := new(Conveyer)
	c.size = size
	c.channels = make(map[string]chan string)
	c.stopping = make(chan struct{})

	return c
}

func (c *Conveyer) channel(name string) chan string {
	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input, output string,
) {
	inputChannel, outputChannel := c.channel(input), c.channel(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string, output string,
) {
	inputChannels := make([]chan string, len(inputs))
	for i, name := range inputs {
		inputChannels[i] = c.channel(name)
	}

	outputChannel := c.channel(output)

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string, outputs []string,
) {
	inputChannel := c.channel(input)
	outputChannels := make([]chan string, len(outputs))

	for i, name := range outputs {
		outputChannels[i] = c.channel(name)
	}

	c.workers = append(c.workers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mu.Unlock()

	workerCtx, cancel := context.WithCancel(ctx)
	failures := make(chan error, 1)

	var workers sync.WaitGroup

	for _, work := range c.workers {
		workers.Add(1)

		go func() {
			defer workers.Done()

			if err := work(workerCtx); err != nil {
				select {
				case failures <- err:
				default:
				}
			}
		}()
	}

	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-failures:
	}

	c.mu.Lock()
	close(c.stopping)
	c.mu.Unlock()

	cancel()
	workers.Wait()
	c.senders.Wait()

	for _, channel := range c.channels {
		close(channel)
	}

	return runErr
}

func (c *Conveyer) Send(input string, data string) error {
	channel, exists := c.channels[input]
	if !exists {
		return errChannelNotFound
	}

	c.mu.Lock()

	select {
	case <-c.stopping:
		c.mu.Unlock()

		return errStopped
	default:
		c.senders.Add(1)
	}
	c.mu.Unlock()

	defer c.senders.Done()

	select {
	case <-c.stopping:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	channel, exists := c.channels[output]
	if !exists {
		return "", errChannelNotFound
	}

	value, ok := <-channel
	if !ok {
		return "undefined", nil
	}

	return value, nil
}

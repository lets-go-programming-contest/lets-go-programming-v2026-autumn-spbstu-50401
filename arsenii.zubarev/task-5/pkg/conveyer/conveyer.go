package conveyer

import (
	"context"
	"errors"
	"sync"
)

var (
	errAlreadyStarted  = errors.New("conveyer already started")
	errChannelNotFound = errors.New("chan not found")
	errStopped         = errors.New("conveyer stopped")
)

type Conveyer struct {
	size      int
	channels  map[string]chan string
	handlers  []func(context.Context) error
	done      chan struct{}
	started   bool
	mutex     sync.RWMutex
	sendMutex sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:      size,
		channels:  make(map[string]chan string),
		handlers:  nil,
		done:      make(chan struct{}),
		started:   false,
		mutex:     sync.RWMutex{},
		sendMutex: sync.RWMutex{},
	}
}

func (c *Conveyer) getOrCreateChannel(name string) chan string {
	channel, ok := c.channels[name]
	if !ok {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) RegisterDecorator(
	handler func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.started {
		return
	}

	inputChannel := c.getOrCreateChannel(input)
	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannel)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.started {
		return
	}

	inputChannels := make([]chan string, len(inputs))
	for i, input := range inputs {
		inputChannels[i] = c.getOrCreateChannel(input)
	}

	outputChannel := c.getOrCreateChannel(output)

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannels, outputChannel)
	})
}

func (c *Conveyer) RegisterSeparator(
	handler func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.started {
		return
	}

	inputChannel := c.getOrCreateChannel(input)

	outputChannels := make([]chan string, len(outputs))
	for i, output := range outputs {
		outputChannels[i] = c.getOrCreateChannel(output)
	}

	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return handler(ctx, inputChannel, outputChannels)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mutex.Lock()
	if c.started {
		c.mutex.Unlock()

		return errAlreadyStarted
	}

	c.started = true
	c.mutex.Unlock()

	ctx, cancel := context.WithCancel(ctx)
	handlerErrors := make(chan error, len(c.handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			err := handler(ctx)
			if err != nil {
				handlerErrors <- err
			}
		}()
	}

	var err error
	select {
	case <-ctx.Done():
	case err = <-handlerErrors:
	}

	close(c.done)
	cancel()
	waitGroup.Wait()

	c.sendMutex.Lock()
	for _, channel := range c.channels {
		close(channel)
	}
	c.sendMutex.Unlock()

	return err
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	channel, ok := c.channels[input]
	c.mutex.RUnlock()

	if !ok {
		return errChannelNotFound
	}

	c.sendMutex.RLock()
	defer c.sendMutex.RUnlock()

	select {
	case <-c.done:
		return errStopped
	default:
	}

	select {
	case <-c.done:
		return errStopped
	case channel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()
	channel, found := c.channels[output]
	c.mutex.RUnlock()

	if !found {
		return "", errChannelNotFound
	}

	data, ok := <-channel
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

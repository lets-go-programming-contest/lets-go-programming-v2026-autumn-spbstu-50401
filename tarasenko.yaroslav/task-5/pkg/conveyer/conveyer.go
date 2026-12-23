package conveyer

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
)

var (
	errAlreadyStarted = errors.New("conveyer already started")
	errUnknownChannel = errors.New("chan not found")
	errStopped        = errors.New("conveyer stopped")
)

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(context.Context) error
	stopped  chan struct{}
	started  atomic.Bool
	sendMu   sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
		handlers: nil,
		stopped:  make(chan struct{}),
		started:  atomic.Bool{},
		sendMu:   sync.RWMutex{},
	}
}

func (c *Conveyer) RegisterDecorator(
	stage func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	incoming := c.getChannel(input)
	outgoing := c.getChannel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return stage(ctx, incoming, outgoing)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	stage func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	incoming := c.getChannels(inputs)
	outgoing := c.getChannel(output)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return stage(ctx, incoming, outgoing)
	})
}

func (c *Conveyer) RegisterSeparator(
	stage func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	incoming := c.getChannel(input)
	outgoing := c.getChannels(outputs)
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return stage(ctx, incoming, outgoing)
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errAlreadyStarted
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stageFailure := make(chan error, 1)

	var runningStages sync.WaitGroup

	for _, stage := range c.handlers {
		runningStages.Add(1)

		go func(stage func(context.Context) error) {
			defer runningStages.Done()

			err := stage(ctx)
			if err != nil {
				select {
				case stageFailure <- err:
					cancel()
				default:
				}
			}
		}(stage)
	}

	<-ctx.Done()
	close(c.stopped)
	runningStages.Wait()
	c.sendMu.Lock()
	for _, registeredChannel := range c.channels {
		close(registeredChannel)
	}
	c.sendMu.Unlock()

	select {
	case err := <-stageFailure:
		return err
	default:
		return nil
	}
}

func (c *Conveyer) Send(input string, data string) error {
	selectedChannel, exists := c.channels[input]
	if !exists {
		return errUnknownChannel
	}

	c.sendMu.RLock()
	defer c.sendMu.RUnlock()

	select {
	case <-c.stopped:
		return errStopped
	default:
	}

	select {
	case <-c.stopped:
		return errStopped
	case selectedChannel <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	registeredChannel, exists := c.channels[output]
	if !exists {
		return "", errUnknownChannel
	}

	data, ok := <-registeredChannel
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

func (c *Conveyer) getChannel(name string) chan string {
	selectedChannel, exists := c.channels[name]
	if !exists {
		selectedChannel = make(chan string, c.size)
		c.channels[name] = selectedChannel
	}

	return selectedChannel
}

func (c *Conveyer) getChannels(names []string) []chan string {
	channels := make([]chan string, len(names))
	for index, name := range names {
		channels[index] = c.getChannel(name)
	}

	return channels
}

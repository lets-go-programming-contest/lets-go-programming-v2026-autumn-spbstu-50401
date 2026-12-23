package conveyer

import (
	"context"
	"errors"
	"slices"
	"sync"
)

var (
	ErrChanNotFound = errors.New("chan not found")
	ErrStopped      = errors.New("conveyer stopped")
)

type task func(ctx context.Context) error

type Conveyer struct {
	size     int
	mutex    sync.RWMutex
	channels map[string]chan string
	tasks    []task
	done     chan struct{}
	doneOnce sync.Once
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		mutex:    sync.RWMutex{},
		channels: make(map[string]chan string),
		tasks:    make([]task, 0),
		done:     make(chan struct{}),
		doneOnce: sync.Once{},
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	channel, exists := c.channels[name]
	if !exists {
		channel = make(chan string, c.size)
		c.channels[name] = channel
	}

	return channel
}

func (c *Conveyer) addTask(newTask task) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.tasks = append(c.tasks, newTask)
}

func (c *Conveyer) snapshotTasks() []task {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return slices.Clone(c.tasks)
}

func (c *Conveyer) RegisterDecorator(
	handler func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	inputChan := c.getOrCreate(input)
	outputChan := c.getOrCreate(output)

	c.addTask(func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChan)
	})
}

func (c *Conveyer) RegisterMultiplexer(
	handler func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	inputChans := make([]chan string, 0, len(inputs))

	for _, name := range inputs {
		inputChans = append(inputChans, c.getOrCreate(name))
	}

	outputChan := c.getOrCreate(output)

	c.addTask(func(ctx context.Context) error {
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

	for _, name := range outputs {
		outputChans = append(outputChans, c.getOrCreate(name))
	}

	c.addTask(func(ctx context.Context) error {
		return handler(ctx, inputChan, outputChans)
	})
}

func (c *Conveyer) Send(input string, data string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	channel, exists := c.channels[input]
	if !exists {
		return ErrChanNotFound
	}

	select {
	case <-c.done:
		return ErrStopped
	default:
	}

	select {
	case channel <- data:
		return nil
	case <-c.done:
		return ErrStopped
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mutex.RLock()

	channel, exists := c.channels[output]

	c.mutex.RUnlock()

	if !exists {
		return "", ErrChanNotFound
	}

	value, isOpen := <-channel
	if !isOpen {
		return "undefined", nil
	}

	return value, nil
}

func (c *Conveyer) shutdown() {
	c.doneOnce.Do(func() {
		close(c.done)

		c.mutex.Lock()
		defer c.mutex.Unlock()

		for _, channel := range c.channels {
			close(channel)
		}
	})
}

func (c *Conveyer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		waitGroup sync.WaitGroup
		errOnce   sync.Once
		firstErr  error
	)

	for _, currentTask := range c.snapshotTasks() {
		waitGroup.Add(1)

		go func(run task) {
			defer waitGroup.Done()

			if err := run(ctx); err != nil {
				errOnce.Do(func() {
					firstErr = err

					cancel()
				})
			}
		}(currentTask)
	}

	waitGroup.Wait()
	c.shutdown()

	return firstErr
}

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

type worker struct {
	execute func(context.Context) error
	outputs []string
}

type Conveyer struct {
	size    int
	mu      sync.RWMutex
	channels map[string]chan string
	workers []worker
	started bool
	stopped bool
	done    chan struct{}
	senders sync.WaitGroup
}

func New(size int) *Conveyer {
	if size < 0 {
		size = 0
	}

	return &Conveyer{
		size:     size,
		mu:       sync.RWMutex{},
		channels: make(map[string]chan string),
		workers:  make([]worker, 0),
		started:  false,
		stopped:  false,
		done:     make(chan struct{}),
		senders:  sync.WaitGroup{},
	}
}

func (c *Conveyer) channelLocked(name string) chan string {
	channel, exists := c.channels[name]
	if exists {
		return channel
	}

	channel = make(chan string, c.size)
	c.channels[name] = channel

	return channel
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
	fn func(
	ctx context.Context,
	input chan string,
	output chan string,
) error,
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
	fn func(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error,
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
	fn func(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error,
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

func countProducers(
	tasks []worker,
	streams map[string]chan string,
) map[chan string]int {
	producers := make(map[chan string]int)

	for _, task := range tasks {
		for _, name := range task.outputs {
			stream, exists := streams[name]
			if !exists {
				continue
			}

			producers[stream]++
		}
	}

	return producers
}


func createFinisher(
	streams map[string]chan string,
	producers map[chan string]int,
) (func([]string), func()) {
	var closeMutex sync.Mutex
	closed := make(map[chan string]bool)

	finish := func(outputs []string) {
		closeMutex.Lock()
		defer closeMutex.Unlock()

		for _, name := range outputs {
			stream, exists := streams[name]
			if !exists || closed[stream] {
				continue
			}

			producers[stream]--

			if producers[stream] == 0 {
				close(stream)
				closed[stream] = true
			}
		}
	}

	closeRemaining := func() {
		closeMutex.Lock()
		defer closeMutex.Unlock()

		for _, stream := range streams {
			if closed[stream] {
				continue
			}

			close(stream)
			closed[stream] = true
		}
	}

	return finish, closeRemaining
}


func waitForWorkers(
	ctx context.Context,
	cancel context.CancelFunc,
	allFinished <-chan struct{},
	errorsFound <-chan error,
) error {
	var executionError error

	select {
	case executionError = <-errorsFound:
		cancel()
	case <-ctx.Done():
		cancel()
	case <-allFinished:
	}

	<-allFinished

	if executionError == nil {
		select {
		case executionError = <-errorsFound:
		default:
		}
	}

	return executionError
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.Lock()

	if c.started || c.stopped {
		c.mu.Unlock()

		return errAlreadyStarted
	}

	c.started = true

	tasks := append([]worker(nil), c.workers...)
	streams := make(map[string]chan string, len(c.channels))

	for name, stream := range c.channels {
		streams[name] = stream
	}

	c.mu.Unlock()

	runContext, cancel := context.WithCancel(ctx)
	defer cancel()

	producers := countProducers(tasks, streams)
	finish, closeRemaining := createFinisher(streams, producers)

	var group sync.WaitGroup
	errorsFound := make(chan error, len(tasks))

	for _, task := range tasks {
		group.Add(1)

		go func(current worker) {
			defer group.Done()
			defer finish(current.outputs)

			if err := current.execute(runContext); err != nil {
				select {
				case errorsFound <- err:
				default:
				}
			}
		}(task)
	}

	allFinished := make(chan struct{})

	go func() {
		group.Wait()
		close(allFinished)
	}()

	executionError := waitForWorkers(
		ctx,
		cancel,
		allFinished,
		errorsFound,
	)

	c.mu.Lock()
	c.stopped = true
	close(c.done)
	c.mu.Unlock()

	c.senders.Wait()

	closeRemaining()

	if executionError != nil {
		return executionError
	}

	return nil
}



func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	stream, exists := c.channels[input]
	if !exists {
		c.mu.Unlock()

		return errChannelNotFound
	}

	if c.stopped {
		c.mu.Unlock()

		return errConveyerStopped
	}

	c.senders.Add(1)
	c.mu.Unlock()

	defer c.senders.Done()

	select {
	case <-c.done:
		return errConveyerStopped
	case stream <- data:
		return nil
	}
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()

	stream, exists := c.channels[output]

	c.mu.RUnlock()

	if !exists {
		return "", errChannelNotFound
	}

	value, open := <-stream
	if !open {
		return "undefined", nil
	}

	return value, nil
}

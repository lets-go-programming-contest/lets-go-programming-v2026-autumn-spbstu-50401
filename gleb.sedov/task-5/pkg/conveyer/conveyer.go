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
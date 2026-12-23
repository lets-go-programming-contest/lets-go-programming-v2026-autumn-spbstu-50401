package conveyer

import (
	"context"
	"errors"
	"sync"
)

var ErrChanNotFound = errors.New("chan not found")

func (c *conveyerStruct) getOrCreateChan(name string) {
	if _, ok := c.channels[name]; ok {
		return
	}

	ch := make(chan string, c.size)

	c.channels[name] = ch
}

func (c *conveyerStruct) RegisterDecorator(
	handlerFunc func(ctx context.Context, input chan string, output chan string) error,
	input string,
	output string,
) {
	c.getOrCreateChan(input)
	c.getOrCreateChan(output)

	c.handlers = append(c.handlers, handlerInfo{
		handlerFunc: handlerFunc,
		inputs:      []string{input},
		outputs:     []string{output},
		typ:         decoratorType,
	})
}

func (c *conveyerStruct) RegisterMultiplexer(
	handlerFunc func(ctx context.Context, inputs []chan string, output chan string) error,
	inputs []string,
	output string,
) {
	for _, in := range inputs {
		c.getOrCreateChan(in)
	}

	c.getOrCreateChan(output)

	c.handlers = append(c.handlers, handlerInfo{
		handlerFunc: handlerFunc,
		inputs:      inputs,
		outputs:     []string{output},
		typ:         multiplexerType,
	})
}

func (c *conveyerStruct) RegisterSeparator(
	handlerFunc func(ctx context.Context, input chan string, outputs []chan string) error,
	input string,
	outputs []string,
) {
	c.getOrCreateChan(input)

	for _, out := range outputs {
		c.getOrCreateChan(out)
	}

	c.handlers = append(c.handlers, handlerInfo{
		handlerFunc: handlerFunc,
		inputs:      []string{input},
		outputs:     outputs,
		typ:         separatorType,
	})
}

func (c *conveyerStruct) runHandler(ctx context.Context, info handlerInfo, errChan chan<- error) {
	inChans := make([]chan string, len(info.inputs))
	for index, name := range info.inputs {
		inChans[index] = c.channels[name]
	}

	outChans := make([]chan string, len(info.outputs))
	for index, name := range info.outputs {
		outChans[index] = c.channels[name]
	}

	var err error

	switch info.typ {
	case decoratorType:
		handlerFunc, ok := info.handlerFunc.(func(context.Context, chan string, chan string) error)
		if ok {
			err = handlerFunc(ctx, inChans[0], outChans[0])
		}
	case multiplexerType:
		handlerFunc, ok := info.handlerFunc.(func(context.Context, []chan string, chan string) error)
		if ok {
			err = handlerFunc(ctx, inChans, outChans[0])
		}
	case separatorType:
		handlerFunc, ok := info.handlerFunc.(func(context.Context, chan string, []chan string) error)
		if ok {
			err = handlerFunc(ctx, inChans[0], outChans)
		}
	}

	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		errChan <- err
	}
}

func (c *conveyerStruct) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(info handlerInfo) {
			defer waitGroup.Done()
			c.runHandler(runCtx, info, errCh)
		}(handler)
	}

	go func() {
		waitGroup.Wait()
		close(errCh)

		for _, ch := range c.channels {
			close(ch)
		}
	}()

	select {
	case <-ctx.Done():
		cancel()
		<-errCh

		return nil
	case err := <-errCh:
		if err != nil {
			cancel()
			<-errCh

			return err
		}

		return nil
	}
}

func (c *conveyerStruct) Send(input string, data string) error {
	ch, exist := c.channels[input]
	if !exist {
		return ErrChanNotFound
	}
	ch <- data

	return nil
}

func (c *conveyerStruct) Recv(output string) (string, error) {
	ch, exist := c.channels[output]
	if !exist {
		return "", ErrChanNotFound
	}

	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

//nolint:ireturn
func New(size int) conveyer {
	return &conveyerStruct{
		size:     size,
		channels: make(map[string]chan string),
		handlers: make([]handlerInfo, 0),
	}
}

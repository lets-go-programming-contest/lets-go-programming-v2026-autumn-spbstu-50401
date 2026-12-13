package conveyer

import (
	"context"
	"sync"
)

type ERR struct{}

func (ERR) Error() string {
	return "chan not found"
}

func New(size int) con {
	if size < 0 {
		size = 0
	}

	pip := con{
		siz:   size,
		chans: make(map[string]chan string),
		funcs: nil,
	}

	return pip
}

type con struct {
	siz   int
	chans map[string]chan string
	funcs []func(context.Context) error
}

func (c *con) RegisterDecorator(
	fnn func(ctx context.Context, inp chan string, out chan string) error,
	inp string,
	out string,
) {
	if c.chans[inp] == nil {
		c.chans[inp] = make(chan string, c.siz)
	}

	if c.chans[out] == nil {
		c.chans[out] = make(chan string, c.siz)
	}

	ccc := func(ctx context.Context) error {
		return fnn(ctx, c.chans[inp], c.chans[out])
	}

	c.funcs = append(c.funcs, ccc)
}

func (c *con) RegisterSeparator(
	fnn func(ctx context.Context, inp chan string, out []chan string) error,
	inp string,
	out []string,
) {
	if c.chans[inp] == nil {
		c.chans[inp] = make(chan string, c.siz)
	}

	ous := make([]chan string, len(out))

	for i, m := range out {
		if c.chans[m] == nil {
			c.chans[m] = make(chan string, c.siz)
		}

		ous[i] = c.chans[m]
	}

	ccc := func(ctx context.Context) error {
		return fnn(ctx, c.chans[inp], ous)
	}

	c.funcs = append(c.funcs, ccc)
}

func (c *con) RegisterMultiplexer(
	fnn func(ctx context.Context, inp []chan string, out chan string) error,
	inp []string,
	out string,
) {
	if c.chans[out] == nil {
		c.chans[out] = make(chan string, c.siz)
	}

	ins := make([]chan string, len(inp))

	for i, m := range inp {
		if c.chans[m] == nil {
			c.chans[m] = make(chan string, c.siz)
		}

		ins[i] = c.chans[m]
	}

	ccc := func(ctx context.Context) error {
		return fnn(ctx, ins, c.chans[out])
	}

	c.funcs = append(c.funcs, ccc)
}

func (c *con) Run(ctx context.Context) error {
	ct2, can := context.WithCancel(ctx)
	defer can()

	stf := make(chan error, 1)

	var wag sync.WaitGroup

	runStage := func(stage func(context.Context) error) {
		defer wag.Done()

		err := stage(ct2)
		if err != nil {
			select {
			case stf <- err:
			default:
			}

			can()
		}
	}

	for _, stage := range c.funcs {
		wag.Add(1)

		go runStage(stage)
	}

	<-ct2.Done()

	can()
	wag.Wait()

	for _, cha := range c.chans {
		close(cha)
	}

	select {
	case err := <-stf:
		return err

	default:
		return nil
	}
}

func (c *con) Send(inp string, dat string) error {
	ret, err := c.chans[inp]
	if !err {
		return ERR{}
	}
	ret <- dat

	return nil
}

func (c *con) Recv(out string) (string, error) {
	ret, err := c.chans[out]
	if !err {
		return "", ERR{}
	}

	str, er2 := <-ret

	if !er2 {
		return "undefined", nil
	}

	return str, nil
}

package conveyer

import (
	"context"
	"sync"
)

var _ conveyer = (*Conveyer)(nil)

func (c *Conveyer) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))

	var waitGroup sync.WaitGroup

	for _, handler := range c.handlers {
		waitGroup.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer waitGroup.Done()

			if err := handler(runCtx); err != nil {
				errCh <- err
			}
		}(handler)
	}

	var runErr error

	select {
	case <-runCtx.Done():
		runErr = ctx.Err()
	case err := <-errCh:
		runErr = err
	}

	cancel()

	waitGroup.Wait()

	c.closeAll()

	return runErr
}

func (c *Conveyer) closeAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}

	for _, channel := range c.chans {
		close(channel)
	}

	c.closed = true
}

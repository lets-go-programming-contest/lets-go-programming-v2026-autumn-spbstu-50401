package conveyer

import (
	"context"
	"sync"
)

func (c *Conveyer) Run(ctx context.Context) error {
	// свой контекст, чтобы уметь останавливать обработчиков самим
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(c.handlers))

	var wg sync.WaitGroup
	for _, h := range c.handlers {
		wg.Add(1)
		go func(h func(ctx context.Context) error) {
			defer wg.Done()
			if err := h(runCtx); err != nil {
				errCh <- err
			}
		}(h)
	}

	var runErr error
	select {
	case <-runCtx.Done():
		runErr = ctx.Err()
	case err := <-errCh:
		runErr = err
	}

	cancel()
	wg.Wait()
	c.closeAll()

	return runErr
}

func (c *Conveyer) closeAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}
	for _, ch := range c.chans {
		close(ch)
	}
	c.closed = true
}

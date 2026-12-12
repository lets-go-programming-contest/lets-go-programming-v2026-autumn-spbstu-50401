package conveyer

import "errors"

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()
	ch, ok := c.chans[input]
	closed := c.closed
	c.mu.Unlock()

	if !ok {
		return errors.New("chan not found")
	}
	if closed {
		return errors.New("conveyer already stopped")
	}

	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()
	ch, ok := c.chans[output]
	c.mu.Unlock()

	if !ok {
		return "", errors.New("chan not found")
	}

	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}

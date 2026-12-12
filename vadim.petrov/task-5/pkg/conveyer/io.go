package conveyer

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	channel, ok := c.chans[input]
	stopped := c.closed

	c.mu.Unlock()

	if !ok {
		return ErrChanNotFound
	}

	if stopped {
		return ErrConveyerStopped
	}

	channel <- data

	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.Lock()

	channel, ok := c.chans[output]

	c.mu.Unlock()

	if !ok {
		return "", ErrChanNotFound
	}

	data, ok := <-channel
	if !ok {
		return "undefined", nil
	}

	return data, nil
}

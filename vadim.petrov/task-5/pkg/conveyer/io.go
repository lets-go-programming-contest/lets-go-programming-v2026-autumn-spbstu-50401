package conveyer

func (c *Conveyer) Send(input string, data string) error {
	c.mu.Lock()

	channel, exists := c.chans[input]
	stopped := c.closed

	c.mu.Unlock()

	if !exists {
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

	channel, exists := c.chans[output]

	c.mu.Unlock()

	if !exists {
		return "", ErrChanNotFound
	}

	data, opened := <-channel
	if !opened {
		return "undefined", nil
	}

	return data, nil
}

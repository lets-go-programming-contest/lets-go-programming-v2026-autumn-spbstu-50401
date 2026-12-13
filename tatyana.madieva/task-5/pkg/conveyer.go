package conveyer

import "errors"

var errChanNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	channels map[string]chan string
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) getOrCreate(name string) chan string {
	ch, ok := c.channels[name]
	if !ok {
		ch = make(chan string, c.size)
		c.channels[name] = ch
	}
	return ch
}

func (c *Conveyer) Send(input string, data string) error {
	ch, ok := c.channels[input]
	if !ok {
		return errChanNotFound
	}
	ch <- data
	return nil
}

func (c *Conveyer) Recv(output string) (string, error) {
	ch, ok := c.channels[output]
	if !ok {
		return "", errChanNotFound
	}
	data, ok := <-ch
	if !ok {
		return "undefined", nil
	}
	return data, nil
}

package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	errCannotDecorate   = errors.New("can't be decorated")
	errNoOutputChannels = errors.New("separator has no output channels")
)

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	const prefix = "decorated: "

	for {
		var value string

		select {
		case <-ctx.Done():
			return nil
		case received, open := <-input:
			if !open {
				return nil
			}

			value = received
		}

		if strings.Contains(value, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		select {
		case <-ctx.Done():
			return nil
		case output <- value:
		}
	}
}

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return errNoOutputChannels
	}

	nextOutput := 0

	for {
		var value string

		select {
		case <-ctx.Done():
			return nil
		case received, open := <-input:
			if !open {
				return nil
			}

			value = received
		}

		select {
		case <-ctx.Done():
			return nil
		case outputs[nextOutput] <- value:
			nextOutput = (nextOutput + 1) % len(outputs)
		}
	}
}

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	if len(inputs) == 0 {
		return nil
	}

	var group sync.WaitGroup

	group.Add(len(inputs))

	for _, source := range inputs {
		go func(input chan string) {
			defer group.Done()

			for {
				var value string

				select {
				case <-ctx.Done():
					return
				case received, open := <-input:
					if !open {
						return
					}

					value = received
				}

				if strings.Contains(value, "no multiplexer") {
					continue
				}

				select {
				case <-ctx.Done():
					return
				case output <- value:
				}
			}
		}(source)
	}

	group.Wait()

	return nil
}

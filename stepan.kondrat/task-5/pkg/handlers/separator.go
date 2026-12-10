package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator requires at least one output channel")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[next] <- value:
				next = (next + 1) % len(outputs)
			}
		}
	}
}

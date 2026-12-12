package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("separator has no outputs")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	next := 0

	for {
		value, ok := receive(ctx, input)
		if !ok || !send(ctx, outputs[next], value) {
			return nil
		}

		next = (next + 1) % len(outputs)
	}
}

package handlers

import (
	"context"
	"errors"
)

var ErrNoOutputChannels = errors.New("no output channels")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputChannels
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case outputs[index%len(outputs)] <- data:
			case <-ctx.Done():
				return nil
			}

			index++
		}
	}
}

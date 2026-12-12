package handlers

import (
	"context"
	"errors"
)

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errors.New("no output channels")
	}

	i := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case outputs[i%len(outputs)] <- data:
			case <-ctx.Done():
				return nil
			}
			i++
		}
	}
}

package handlers

import (
	"context"
	"errors"
)

var errEmptyOutputs = errors.New("empty output array")

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errEmptyOutputs
	}

	outputIndex := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case inputString, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[outputIndex] <- inputString:
				outputIndex += 1
				outputIndex %= len(outputs)
			}
		}
	}
}

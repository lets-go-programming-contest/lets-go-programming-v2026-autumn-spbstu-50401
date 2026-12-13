package handlers

import (
	"context"
	"errors"
	"strings"
)

var errDecoration = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errDecoration
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			if !send(ctx, output, data) {
				return nil
			}
		}
	}

	return nil
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	next := 0

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok || !send(ctx, outputs[next], data) {
				return nil
			}

			next = (next + 1) % len(outputs)
		}
	}

	return nil
}

func send(ctx context.Context, output chan string, data string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- data:
		return true
	}
}

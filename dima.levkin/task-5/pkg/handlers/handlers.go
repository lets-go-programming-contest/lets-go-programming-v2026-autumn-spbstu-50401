package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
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

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()

			for ctx.Err() == nil {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-input:
					if !ok {
						return
					}

					if !strings.Contains(data, "no multiplexer") && !send(ctx, output, data) {
						return
					}
				}
			}
		}()
	}

	workers.Wait()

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

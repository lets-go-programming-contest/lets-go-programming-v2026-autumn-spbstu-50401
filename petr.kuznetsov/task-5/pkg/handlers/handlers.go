package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	ErrCannotDecorate = errors.New("can't be decorated")
	ErrNoOutputs      = errors.New("separator needs an output channel")
)

func send(ctx context.Context, output chan string, data string) bool {
	select {
	case output <- data:
		return true
	case <-ctx.Done():
		return false
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return ErrCannotDecorate
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			if !send(ctx, output, data) {
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	next := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if !send(ctx, outputs[next], data) {
				return nil
			}

			next = (next + 1) % len(outputs)
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup
	for _, input := range inputs {
		readers.Add(1)

		go func(source chan string) {
			defer readers.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case data, ok := <-source:
					if !ok {
						return
					}

					if strings.Contains(data, "no multiplexer") {
						continue
					}

					if !send(ctx, output, data) {
						return
					}
				}
			}
		}(input)
	}

	readers.Wait()

	return nil
}

package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	errCannotDecorate = errors.New("can't be decorated")
	errNoOutputs      = errors.New("separator has no output channels")
)

func receive(ctx context.Context, input chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case value, ok := <-input:
		return value, ok
	}
}

func forward(ctx context.Context, output chan string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	const prefix = "decorated: "

	for {
		value, ok := receive(ctx, input)
		if !ok {
			return nil
		}

		if strings.Contains(value, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		if !forward(ctx, output, value) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	index := 0

	for {
		value, ok := receive(ctx, input)
		if !ok || !forward(ctx, outputs[index], value) {
			return nil
		}

		index = (index + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup
	for _, input := range inputs {
		workers.Add(1)

		go func() {
			defer workers.Done()

			for {
				value, ok := receive(ctx, input)
				if !ok {
					return
				}

				if !strings.Contains(value, "no multiplexer") && !forward(ctx, output, value) {
					return
				}
			}
		}()
	}

	workers.Wait()

	return nil
}

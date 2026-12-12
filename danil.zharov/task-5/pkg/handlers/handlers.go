package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
)

const (
	decoratorPrefix     = "decorated: "
	noDecoratorMarker   = "no decorator"
	noMultiplexerMarker = "no multiplexer"
)

var (
	ErrCantBeDecorated = errors.New("can't be decorated")
	ErrNoOutputs       = errors.New("separator has no outputs")
)

func PrefixDecoratorFunc(ctx context.Context, input, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, noDecoratorMarker) {
				return fmt.Errorf("%w: %s", ErrCantBeDecorated, data)
			}

			if !strings.HasPrefix(data, decoratorPrefix) {
				data = decoratorPrefix + data
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- data:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	position := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[position] <- data:
			}

			position = (position + 1) % len(outputs)
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, input := range inputs {
		waitGroup.Add(1)

		go func() {
			defer waitGroup.Done()

			forwardToOutput(ctx, input, output)
		}()
	}

	waitGroup.Wait()

	return nil
}

func forwardToOutput(ctx context.Context, input, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(data, noMultiplexerMarker) {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case output <- data:
			}
		}
	}
}

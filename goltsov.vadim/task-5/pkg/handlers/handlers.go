package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratedPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var ErrCantBeDecorated = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case value, isOpen := <-input:
			if !isOpen {
				return nil
			}

			if strings.Contains(value, noDecorator) {
				return ErrCantBeDecorated
			}

			if !strings.HasPrefix(value, decoratedPrefix) {
				value = decoratedPrefix + value
			}

			select {
			case output <- value:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return nil
	}

	index := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case value, isOpen := <-input:
			if !isOpen {
				return nil
			}

			select {
			case outputs[index%len(outputs)] <- value:
			case <-ctx.Done():
				return nil
			}

			index++
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, inputChan := range inputs {
		waitGroup.Add(1)

		go func(source chan string) {
			defer waitGroup.Done()

			forward(ctx, source, output)
		}(inputChan)
	}

	waitGroup.Wait()

	return nil
}

func forward(ctx context.Context, source chan string, output chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, isOpen := <-source:
			if !isOpen {
				return
			}

			if strings.Contains(value, noMultiplexer) {
				continue
			}

			select {
			case output <- value:
			case <-ctx.Done():
				return
			}
		}
	}
}

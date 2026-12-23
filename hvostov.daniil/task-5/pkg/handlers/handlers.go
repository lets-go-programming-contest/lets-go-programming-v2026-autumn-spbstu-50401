package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	decoratorPrefix = "decorated: "
	noDecorator     = "no decorator"
	noMultiplexer   = "no multiplexer"
)

var (
	ErrCannotBeDecorated = errors.New("can't be decorated")
	ErrNoInputChans      = errors.New("no input channels")
	ErrNoOutputChans     = errors.New("no output channels")
)

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(item, noDecorator) {
				return ErrCannotBeDecorated
			}

			if !strings.HasPrefix(item, decoratorPrefix) {
				item = decoratorPrefix + item
			}

			select {
			case <-ctx.Done():
				return nil
			case output <- item:
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputChans
	}

	count := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case item, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case <-ctx.Done():
				return nil
			case outputs[count%len(outputs)] <- item:
			}

			count++
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return ErrNoInputChans
	}

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, input := range inputs {
		go func(input chan string) {
			defer waitGroup.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-input:
					if !ok {
						return
					}

					if strings.Contains(item, noMultiplexer) {
						continue
					}

					select {
					case <-ctx.Done():
						return
					case output <- item:
					}
				}
			}
		}(input)
	}

	waitGroup.Wait()

	return nil
}

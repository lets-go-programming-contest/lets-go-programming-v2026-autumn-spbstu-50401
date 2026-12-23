package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

const (
	forbiddenPrefix       = "no decorator"
	prefixToAdd           = "decorated: "
	multiplexContainsPart = "no multiplexer"
)

var (
	ErrCannotDecorate = errors.New("can't be decorated")
	ErrNoOutputs      = errors.New("no output channels")
)

func forwardToIntermediate(
	ctx context.Context,
	inputChan chan string,
	intermediateChan chan<- string,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-inputChan:
			if !ok {
				return
			}

			select {
			case intermediateChan <- data:
			case <-ctx.Done():
				return
			}
		}
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil

		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, forbiddenPrefix) {
				return ErrCannotDecorate
			}

			if !strings.HasPrefix(data, prefixToAdd) {
				data = prefixToAdd + data
			}

			select {
			case output <- data:

			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return ErrNoOutputs
	}

	idx := 0

	for {
		select {
		case <-ctx.Done():
			return nil

		case data, ok := <-input:
			if !ok {
				return nil
			}

			select {
			case outputs[idx] <- data:
				idx++
				if idx == len(outputs) {
					idx = 0
				}
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	if len(inputs) == 0 {
		return nil
	}

	intermediate := make(chan string)

	var waitGroup sync.WaitGroup

	waitGroup.Add(len(inputs))

	for _, inputChan := range inputs {
		go forwardToIntermediate(ctx, inputChan, intermediate, &waitGroup)
	}

	go func() {
		waitGroup.Wait()
		close(intermediate)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil

		case data, ok := <-intermediate:
			if !ok {
				return nil
			}

			if strings.Contains(data, multiplexContainsPart) {
				continue
			}

			select {
			case output <- data:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

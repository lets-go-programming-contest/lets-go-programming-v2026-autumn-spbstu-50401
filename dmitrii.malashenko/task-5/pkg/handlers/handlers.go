package handlers

import (
	"context"
	"errors"
	"strings"
	"sync"
)

var (
	errNoDecorator      = errors.New("can't be decorated")
	errNoOutputChannels = errors.New("no output channels")
)

func receive(ctx context.Context, input <-chan string) (string, bool) {
	select {
	case <-ctx.Done():
		return "", false
	case value, channelOpen := <-input:
		return value, channelOpen
	}
}

func send(ctx context.Context, output chan<- string, value string) bool {
	select {
	case <-ctx.Done():
		return false
	case output <- value:
		return true
	}
}

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "

	for {
		value, channelOpen := receive(ctx, input)
		if !channelOpen {
			return nil
		}

		if strings.Contains(value, "no decorator") {
			return errNoDecorator
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		if !send(ctx, output, value) {
			return nil
		}
	}
}

func SeparatorFunc(ctx context.Context, input chan string, outputs []chan string) error {
	if len(outputs) == 0 {
		return errNoOutputChannels
	}

	nextIndex := 0

	for {
		value, channelOpen := receive(ctx, input)
		if !channelOpen || !send(ctx, outputs[nextIndex], value) {
			return nil
		}

		nextIndex = (nextIndex + 1) % len(outputs)
	}
}

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var waitGroup sync.WaitGroup

	for _, inputChannel := range inputs {
		waitGroup.Add(1)

		go func(srcChan chan string) {
			defer waitGroup.Done()
			forwardData(ctx, srcChan, output)
		}(inputChannel)
	}

	waitGroup.Wait()

	return nil
}

func forwardData(ctx context.Context, inputChannel <-chan string, outputChannel chan<- string) {
	for {
		value, channelOpen := receive(ctx, inputChannel)
		if !channelOpen {
			return
		}

		if strings.Contains(value, "no multiplexer") {
			continue
		}

		if !send(ctx, outputChannel, value) {
			return
		}
	}
}

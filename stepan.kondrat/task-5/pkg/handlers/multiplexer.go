package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var workers sync.WaitGroup

	for _, input := range inputs {
		workers.Add(1)

		go func(input <-chan string) {
			defer workers.Done()

			forwardInput(ctx, input, output)
		}(input)
	}

	workers.Wait()

	return nil
}

func forwardInput(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-input:
			if !ok {
				return
			}

			if strings.Contains(value, "no multiplexer") {
				continue
			}

			select {
			case <-ctx.Done():
				return
			case output <- value:
			}
		}
	}
}

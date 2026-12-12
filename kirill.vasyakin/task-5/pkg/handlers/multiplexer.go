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

		go func() {
			defer workers.Done()

			forward(ctx, input, output)
		}()
	}

	workers.Wait()

	return nil
}

func forward(ctx context.Context, input <-chan string, output chan<- string) {
	for {
		value, ok := receive(ctx, input)
		if !ok {
			return
		}

		if strings.Contains(value, "no multiplexer") {
			continue
		}

		if !send(ctx, output, value) {
			return
		}
	}
}

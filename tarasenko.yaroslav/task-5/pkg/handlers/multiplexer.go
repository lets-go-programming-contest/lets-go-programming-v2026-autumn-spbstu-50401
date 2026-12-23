package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(ctx context.Context, inputs []chan string, output chan string) error {
	var readers sync.WaitGroup

	for _, input := range inputs {
		readers.Add(1)

		go func(input chan string) {
			defer readers.Done()

			for {
				var (
					incomingText string
					okey         bool
				)

				select {
				case <-ctx.Done():
					return
				case incomingText, okey = <-input:
				}

				if !okey {
					return
				}

				if strings.Contains(incomingText, "no multiplexer") {
					continue
				}

				select {
				case <-ctx.Done():
					return
				case output <- incomingText:
				}
			}
		}(input)
	}

	readers.Wait()

	return nil
}

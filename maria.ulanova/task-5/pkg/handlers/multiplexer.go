package handlers

import (
	"context"
	"strings"
	"sync"
)

func MultiplexerFunc(
	ctx context.Context,
	inputs []chan string,
	output chan string,
) error {
	var wg sync.WaitGroup

	for _, input := range inputs {
		wg.Add(1)

		go func(channel chan string) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-channel:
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
		}(input)
	}

	wg.Wait()

	return nil
}

package handlers

import (
	"context"
	"strings"
	"sync"
)

type ERR struct{}

func (ERR) Error() string {
	return "can't be decorated"
}

func PrefixDecoratorFunc(ctx context.Context, inp chan string, out chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case str, err := <-inp:
			if !err {
				return nil
			}

			if strings.Contains(str, "no decorator") {
				return ERR{}
			}

			if (len(str) >= 10 && str[:10] != "decorated:") || len(str) < 10 {
				str = "decorated: " + str
			}
			select {
			case out <- str:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func SeparatorFunc(ctx context.Context, inp chan string, out []chan string) error {
	ite := 0

	for {
		select {
		case str, err := <-inp:
			if !err {
				return nil
			}
			select {
			case out[ite] <- str:
			case <-ctx.Done():
				return nil
			}

			ite++

			if ite == len(out) {
				ite = 0
			}
		case <-ctx.Done():
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inp []chan string, out chan string) error {
	var wag sync.WaitGroup

	ite := 0

	worker := func(ite2 int) {
		defer wag.Done()

		for {
			select {
			case str, err := <-inp[ite2]:
				if !err {
					return
				}

				if !strings.Contains(str, "no multiplexer") {
					select {
					case out <- str:
					case <-ctx.Done():
						return
					}
				}

			case <-ctx.Done():
				return
			}
		}
	}

	for ite < len(inp) {
		wag.Add(1)

		go worker(ite)

		ite++
	}

	wag.Wait()

	return nil
}

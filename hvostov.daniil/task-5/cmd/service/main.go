package main

import (
	"context"
	"fmt"
	"os"

	"github.com/PodySIN/task-5/pkg/conveyer"
	"github.com/PodySIN/task-5/pkg/handlers"
)

const bufferSize = 5

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	pipeline := conveyer.New(bufferSize)

	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "src", "mid")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "mid", []string{"out1", "out2"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"out1", "out2"}, "final")

	items := []string{"hello", "world", "foo", "bar", "baz"}
	for _, item := range items {
		if err := pipeline.Send("src", item); err != nil {
			return fmt.Errorf("send %q: %w", item, err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)

	go func() { errCh <- pipeline.Run(ctx) }()

	for range items {
		res, err := pipeline.Recv("final")
		if err != nil {
			return fmt.Errorf("recv: %w", err)
		}

		if res == conveyer.Undefined {
			break
		}

		_, _ = fmt.Fprintln(os.Stdout, res)
	}

	cancel()

	return <-errCh
}

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/z1u1b/task-5/pkg/conveyer"
	"github.com/z1u1b/task-5/pkg/handlers"
)

func main() {
	pipeline := conveyer.New(1)
	pipeline.RegisterDecorator(handlers.PrefixDecoratorFunc, "input", "decorated")
	pipeline.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"left", "right"})
	pipeline.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"left", "right"}, "output")

	ctx, cancel := context.WithCancel(context.Background())

	runResult := make(chan error)
	go func() {
		runResult <- pipeline.Run(ctx)
	}()

	for _, line := range []string{"first", "second"} {
		err := pipeline.Send("input", line)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)

			break
		}

		result, err := pipeline.Recv("output")
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)

			break
		}

		_, err = fmt.Fprintln(os.Stdout, result)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)

			break
		}
	}

	cancel()

	err := <-runResult
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
	}
}

package main

import (
	"context"
	"fmt"

	"github.com/vadimptrrrr/task-5/pkg/conveyer"
	"github.com/vadimptrrrr/task-5/pkg/handlers"
)

func main() {
	c := conveyer.New(5)

	c.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	c.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})
	c.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, "out")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runDone := make(chan error, 1)
	go func() {
		runDone <- c.Run(ctx)
	}()

	go func() {
		for _, s := range []string{"hello", "world", "no multiplexer", "go"} {
			if err := c.Send("in", s); err != nil {
				fmt.Println("send:", err)
				return
			}
		}
	}()

	for i := 0; i < 3; i++ {
		data, err := c.Recv("out")
		if err != nil {
			fmt.Println("recv:", err)
			break
		}
		fmt.Println("из конвейера:", data)
	}

	cancel()
	fmt.Println("Run завершился:", <-runDone)

	fmt.Println(c.Recv("out"))
}

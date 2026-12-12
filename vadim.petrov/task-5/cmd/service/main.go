package main

import (
	"context"
	"log"

	"github.com/vadimptrrrr/task-5/pkg/conveyer"
	"github.com/vadimptrrrr/task-5/pkg/handlers"
)

func main() {
	conv := conveyer.New(5)

	conv.RegisterDecorator(handlers.PrefixDecoratorFunc, "in", "decorated")
	conv.RegisterSeparator(handlers.SeparatorFunc, "decorated", []string{"first", "second"})
	conv.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"first", "second"}, "out")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runDone := make(chan error, 1)

	go func() {
		runDone <- conv.Run(ctx)
	}()

	go func() {
		for _, text := range []string{"hello", "world", "no multiplexer", "go"} {
			if err := conv.Send("in", text); err != nil {
				log.Println("send:", err)

				return
			}
		}
	}()

	for range 3 {
		data, err := conv.Recv("out")
		if err != nil {
			log.Println("recv:", err)

			break
		}

		log.Println("из конвейера:", data)
	}

	cancel()

	log.Println("Run завершился:", <-runDone)

	value, err := conv.Recv("out")
	log.Println(value, err)
}

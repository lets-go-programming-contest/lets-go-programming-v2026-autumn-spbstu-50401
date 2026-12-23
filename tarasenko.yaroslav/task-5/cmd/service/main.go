package main

import (
	"context"
	"log"
	"os"

	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-5/pkg/conveyer"
	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-5/pkg/handlers"
)

func main() {
	console := log.New(os.Stdout, "", 0)
	demo := conveyer.New(1)

	demo.RegisterSeparator(handlers.SeparatorFunc, "input", []string{"smth", "smth2"})
	demo.RegisterMultiplexer(handlers.MultiplexerFunc, []string{"decorated", "smth2"}, "output")
	demo.RegisterDecorator(handlers.PrefixDecoratorFunc, "smth", "decorated")

	demoContext, stopDemo := context.WithCancel(context.Background())
	defer stopDemo()

	demoDone := make(chan error, 1)

	go func() {
		demoDone <- demo.Run(demoContext)
	}()

	for _, input := range []string{"cute", "not so cute"} {
		err := demo.Send("input", input)
		if err != nil {
			console.Println(err)

			return
		}

		received, err := demo.Recv("output")
		if err != nil {
			console.Println(err)

			return
		}

		console.Println("Output:", received)
	}

	err := demo.Send("input", "no decorator")
	if err != nil {
		console.Println(err)

		return
	}

	err = <-demoDone
	console.Println("Run error:", err)
}

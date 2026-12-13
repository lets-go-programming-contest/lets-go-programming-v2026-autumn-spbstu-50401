package handlers

import (
	"context"
	"strings"
	"testing"
)

func TestPrefixDecorator(t *testing.T) {
	input := make(chan string, 1)
	output := make(chan string, 1)

	input <- "hello"
	close(input)

	err := PrefixDecoratorFunc(context.Background(), input, output)
	if err != nil {
		t.Fatal(err)
	}

	result := <-output
	if result != "decorated: hello" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestPrefixDecoratorError(t *testing.T) {
	input := make(chan string, 1)
	output := make(chan string, 1)

	input <- "no decorator"
	close(input)

	err := PrefixDecoratorFunc(context.Background(), input, output)
	if err == nil || !strings.Contains(err.Error(), "can't be decorated") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSeparator(t *testing.T) {
	input := make(chan string, 2)
	first := make(chan string, 2)
	second := make(chan string, 2)

	input <- "first"
	input <- "second"
	close(input)

	outputs := []chan string{first, second}

	if err := SeparatorFunc(context.Background(), input, outputs); err != nil {
		t.Fatal(err)
	}

	if <-first != "first" || <-second != "second" {
		t.Fatal("incorrect separation")
	}
}

func TestMultiplexer(t *testing.T) {
	input := make(chan string, 2)
	output := make(chan string, 2)

	input <- "hello"
	input <- "no multiplexer"
	close(input)

	if err := MultiplexerFunc(
		context.Background(),
		[]chan string{input},
		output,
	); err != nil {
		t.Fatal(err)
	}

	if value := <-output; value != "hello" {
		t.Fatalf("unexpected result: %s", value)
	}

	if len(output) != 0 {
		t.Fatal("filtered value was not removed")
	}
}

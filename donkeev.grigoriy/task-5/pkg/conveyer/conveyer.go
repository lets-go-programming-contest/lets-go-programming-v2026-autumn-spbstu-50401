package conveyer

import (
	"context"
)

type handlerType int

const (
	decoratorType handlerType = iota
	multiplexerType
	separatorType
)

type conveyer interface {
	RegisterDecorator(
		handlerFunc func(
			ctx context.Context,
			input chan string,
			output chan string,
		) error,
		input string,
		output string,
	)
	RegisterMultiplexer(
		handlerFunc func(
			ctx context.Context,
			inputs []chan string,
			output chan string,
		) error,
		inputs []string,
		output string,
	)
	RegisterSeparator(
		handlerFunc func(
			ctx context.Context,
			input chan string,
			outputs []chan string,
		) error,
		input string,
		outputs []string,
	)
	Run(ctx context.Context) error
	Send(input string, data string) error
	Recv(output string) (string, error)
}

type handlerInfo struct {
	handlerFunc interface{}
	inputs      []string
	outputs     []string
	typ         handlerType
}
type conveyerStruct struct {
	size     int
	channels map[string]chan string
	handlers []handlerInfo
}

var _ conveyer = (*conveyerStruct)(nil)

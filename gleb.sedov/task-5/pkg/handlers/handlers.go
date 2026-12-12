package handlers

import (
	"context"
	"errors"
	"strings"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(
	ctx context.Context,
	input chan string,
	output chan string,
) error {
	const prefix = "decorated: "

	for {
		var value string

		select {
		case <-ctx.Done():
			return nil

		case received, open := <-input:
			if !open {
				return nil
			}
			value = received
		}

		if strings.Contains(value, "no decorator") {
			return errCannotDecorate
		}

		if !strings.HasPrefix(value, prefix) {
			value = prefix + value
		}

		select {
		case <-ctx.Done():
			return nil

		case output <- value:
		}
	}
}
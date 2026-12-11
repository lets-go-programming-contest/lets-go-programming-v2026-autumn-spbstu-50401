package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var errCannotDecorate = errors.New("can't be decorated")

func PrefixDecoratorFunc(ctx context.Context, input chan string, output chan string) error {
	const prefix = "decorated: "

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("decorator: %w", ctx.Err())
		case data, ok := <-input:
			if !ok {
				return nil
			}

			if strings.Contains(data, "no decorator") {
				return errCannotDecorate
			}

			if !strings.HasPrefix(data, prefix) {
				data = prefix + data
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("decorator: %w", ctx.Err())
			case output <- data:
			}
		}
	}
}

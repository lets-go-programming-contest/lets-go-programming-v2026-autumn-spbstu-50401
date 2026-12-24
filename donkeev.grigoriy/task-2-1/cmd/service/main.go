package main

import (
	"errors"
	"fmt"
)

const (
	minTemperature = 15
	maxTemperature = 30
)

var errUnknownOperation = errors.New("unknown operation")

type temperatureRange struct {
	lower int
	upper int
}

func (r *temperatureRange) apply(operator string, value int) error {
	switch operator {
	case ">=":
		r.lower = max(r.lower, value)
	case "<=":
		r.upper = min(r.upper, value)
	default:
		return fmt.Errorf("%w: %s", errUnknownOperation, operator)
	}

	return nil
}

func (r *temperatureRange) optimal() int {
	if r.lower > r.upper {
		return -1
	}

	return r.lower
}

func processDepartment() error {
	var employees int

	if _, err := fmt.Scan(&employees); err != nil {
		return fmt.Errorf("reading employee count: %w", err)
	}

	allowed := temperatureRange{
		lower: minTemperature,
		upper: maxTemperature,
	}

	for range employees {
		var (
			operator string
			value    int
		)

		if _, err := fmt.Scan(&operator, &value); err != nil {
			return fmt.Errorf("reading restriction: %w", err)
		}

		if err := allowed.apply(operator, value); err != nil {
			return err
		}

		fmt.Println(allowed.optimal())
	}

	return nil
}

func main() {
	var departments int

	if _, err := fmt.Scan(&departments); err != nil {
		fmt.Println("Input error:", err)

		return
	}

	for range departments {
		if err := processDepartment(); err != nil {
			fmt.Println(err)

			return
		}
	}
}

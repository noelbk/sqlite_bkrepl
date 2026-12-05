// Package retry is a minimal stand-in for github.com/Rican7/retry.
package retry

import "dqbench/godqlite/retry/strategy"

func Retry(action func(attempt uint) error, strategies ...strategy.Strategy) error {
	var err error
	for attempt := uint(0); ; attempt++ {
		for _, s := range strategies {
			if !s(attempt) {
				return err
			}
		}
		if err = action(attempt); err == nil {
			return nil
		}
	}
}

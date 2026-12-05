package backoff

import "time"

func BinaryExponential(factor time.Duration) func(uint) time.Duration {
	return func(a uint) time.Duration { return factor * time.Duration(uint64(1)<<a) }
}

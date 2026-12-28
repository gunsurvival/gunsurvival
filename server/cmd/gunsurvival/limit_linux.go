package main

import (
	"fmt"
	"syscall"
)

// limitMemory makes this process fail instead of taking more.
func limitMemory(most uint64) error {
	if err := syscall.Setrlimit(syscall.RLIMIT_DATA, &syscall.Rlimit{Cur: most, Max: most}); err != nil {
		return fmt.Errorf("limit the memory: %w", err)
	}
	return nil
}

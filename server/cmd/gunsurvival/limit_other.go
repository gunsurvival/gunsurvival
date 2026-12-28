//go:build !linux

package main

// limitMemory is only for Linux, where the game runs. Elsewhere a trial has only its time.
func limitMemory(uint64) error { return nil }

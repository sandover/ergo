package main

import "os"

// Go's ProcessState does not expose peak working set on Windows.
func peakRSS(_ *os.ProcessState) *int64 { return nil }

package utils

import (
	"fmt"
	"os"
	"runtime"
)

func ResidentMemory() uint64 {
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/proc/self/statm")
		if err == nil {
			var total, resident uint64
			if _, err := fmt.Sscan(string(data), &total, &resident); err == nil {
				return resident * uint64(os.Getpagesize())
			}
		}
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	return mem.Sys - mem.HeapReleased
}

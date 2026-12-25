//go:build ignore

package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	start := time.Now().UnixNano()
	for i := 1; ; i++ {
		body := []byte(fmt.Sprintf("%d %d %d\n", os.Getpid(), start, i))
		if os.WriteFile("/data/.beat.tmp", body, 0644) == nil {
			os.Rename("/data/.beat.tmp", "/data/beat")
		}
		time.Sleep(300 * time.Millisecond)
	}
}

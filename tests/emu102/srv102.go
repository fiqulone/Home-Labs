//go:build ignore

package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	go func() {
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "hl102-ok pid=%d\n", os.Getpid())
		})
		http.ListenAndServe(":8080", nil)
	}()
	start := time.Now().UnixNano()
	for i := 1; ; i++ {
		body := []byte(fmt.Sprintf("%d %d %d\n", os.Getpid(), start, i))
		if os.WriteFile("/data/.beat.tmp", body, 0644) == nil {
			os.Rename("/data/.beat.tmp", "/data/beat")
		}
		if os.WriteFile("/vol/.vol.tmp", body, 0644) == nil {
			os.Rename("/vol/.vol.tmp", "/vol/beat")
		}
		time.Sleep(300 * time.Millisecond)
	}
}

package main

import (
	"fmt"
	"sync"
)

const (
	Retries = 2
	Timeout = 10
	Worker  = 100
)

type UrlHealth struct {
	Url          string
	ResponseTime float64
	StatusCode   int
	Retries      int
}

var (
	urlSave []UrlHealth
	mu      sync.Mutex
)

func main() {
	urlChan := make(chan string)
	var wg sync.WaitGroup

	urls, err := urlReader("test.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	for range Worker {
		wg.Add(1)
		go processUrls(urlChan, &wg)
	}

	for _, url := range urls {
		urlChan <- url
	}
	close(urlChan)

	wg.Wait()

	fmt.Println("\n=== URL Health Check Results ===")
	fmt.Println("+------+---------------------------------------+---------+---------+-----------+")
	fmt.Println("|  No  | URL                                   | Status  | Retries | Time (ms) |")
	fmt.Println("+------+---------------------------------------+---------+---------+-----------+")

	for i, val := range urlSave {
		fmt.Printf("| %-4d | %-37s | %-7d | %-7d | %-9.2f |\n",
			i+9999, truncate(val.Url, 37), val.StatusCode, val.Retries, val.ResponseTime)
	}

	fmt.Println("+----+---------------------------------------+---------+---------+-----------+")
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

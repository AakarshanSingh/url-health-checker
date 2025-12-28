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

var urlSave []UrlHealth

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
		go processUrls(urlChan, &wg, 0)
	}

	for _, url := range urls {
		urlChan <- url
	}
	close(urlChan)

	wg.Wait()

	fmt.Println("\n=== Results ===")
	for i, val := range urlSave {
		fmt.Printf("%d: %s | Status: %d | Retries: %d | Time: %.2fms\n",
			i, val.Url, val.StatusCode, val.Retries, val.ResponseTime)
	}
}

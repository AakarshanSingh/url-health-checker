package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func processUrls(urlChan chan string, wg *sync.WaitGroup) {
	defer wg.Done()

	for urlStr := range urlChan {
		checkUrl(urlStr, 0)
	}
}

func checkUrl(urlStr string, retries int) {
	if retries >= Retries {
		saveResult(UrlHealth{
			Url:        urlStr,
			StatusCode: 500,
			Retries:    retries,
		})
		return
	}

	fmt.Println("Start processing:", urlStr)

	start := time.Now()
	resp, err := http.Get(urlStr)
	duration := time.Since(start).Seconds() * 1000

	if err != nil {
		fmt.Println("Error:", err)
		checkUrl(urlStr, retries+1)
		return
	}
	defer resp.Body.Close()

	saveResult(UrlHealth{
		Url:          urlStr,
		StatusCode:   resp.StatusCode,
		Retries:      retries,
		ResponseTime: duration,
	})

}

func saveResult(result UrlHealth) {
	mu.Lock()
	urlSave = append(urlSave, result)
	mu.Unlock()
}

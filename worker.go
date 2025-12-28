package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func processUrls(url chan string, wg *sync.WaitGroup, retries int) {
	defer wg.Done()

	urlStr, ok := <-url
	if !ok {
		return
	}

	if retries >= Retries {
		urlSave = append(urlSave, UrlHealth{
			Url:        urlStr,
			StatusCode: 500,
			Retries:    retries,
		})
		return
	}

	fmt.Println("Processing:", urlStr)

	start := time.Now()
	resp, err := http.Get(urlStr)
	duration := time.Since(start).Seconds() * 1000

	if err != nil {
		fmt.Println("Error:", err)
		urlSave = append(urlSave, UrlHealth{
			Url:          urlStr,
			StatusCode:   0,
			Retries:      retries,
			ResponseTime: duration,
		})
		return
	}
	defer resp.Body.Close()

	urlSave = append(urlSave, UrlHealth{
		Url:          urlStr,
		StatusCode:   resp.StatusCode,
		Retries:      retries,
		ResponseTime: duration,
	})
}

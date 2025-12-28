package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func urlReader(path string) ([]string, error) {
	var urls []string
	fileHandle, err := os.Open(path)

	if err != nil {
		return nil, err
	}

	defer fileHandle.Close()
	scanner := bufio.NewReader(fileHandle)
	for {
		url, err := scanner.ReadString('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error reading from file: %w", err)
		}
		cleanUrl := strings.ReplaceAll(url, "\n", "")
		cleanUrl = strings.ReplaceAll(cleanUrl, "\r", "")
		urls = append(urls, cleanUrl)
	}
	return urls, nil
}

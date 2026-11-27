package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err error
}

func checkURL(httpClient *http.Client, url string, results chan<- Result, wg *sync.WaitGroup){
	defer wg.Done()

	start := time.Now()
	response, err := httpClient.Get(url)
	duration := time.Since(start)

	if err != nil {
		results <- Result{
			URL:        url,
			Duration: duration,
			Err: err,
		}
		fmt.Printf("Error checking URL %s: %v\n", url, err)
		return
	}
	defer response.Body.Close()

	results <- Result{
		URL:        url,
		StatusCode: response.StatusCode,
		Duration:   duration,
	}
}

var urls = []string{
	"https://go.dev",
	"https://github.com",
	"https://www.google.com",
	"https://stackoverflow.com",
	"https://httpbin.org/delay/2", // Simulates a slow 2-second server
	"https://httpbin.org/status/500",
	"https://this-domain-does-not-exist-12345.com",
}

func main() {

	httpClient := &http.Client{
		Timeout: 5 * time.Second,
	}

	var results = make(chan Result, len(urls))
	var wg sync.WaitGroup

	totalStart := time.Now()
	for _, url := range urls {
		wg.Add(1)
		go checkURL(httpClient, url, results,&wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		if res.Err != nil {
			fmt.Printf("[DOWN] %-42s | %v (err: %v)\n", res.URL, res.Duration.Round(time.Millisecond), res.Err)
			continue
		}
		fmt.Printf("[%d]  %-42s | %v\n", res.StatusCode, res.URL, res.Duration.Round(time.Millisecond))
	}

	fmt.Printf("\nChecked %d sites concurrently in %v\n", len(urls), time.Since(totalStart).Round(time.Millisecond))
}
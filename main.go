package main

import (
	"log"
	"net/http"
	"time"
)

var (
	endpoints = []string{
		"https://google.com",
		"https://google.com",
		"https://google.com",
	}
	retryCount     = 3
	healthStatuses = make(map[string]bool)
)

func status(endpoint string, retry int) bool {
	if retry == 0 {
		return false
	}
	resp, err := http.Get(endpoint)
	if resp.StatusCode != 200 || err != nil {
		log.Printf("Health check failed for endpoint %s", endpoint)
		status(endpoint, retry-1)
	}
	log.Printf("Health check passed for endpoint  %s", endpoint)
	return true
}

func healthCheck() {

	for _, endpoint := range endpoints {
		log.Printf("Starting health check for %s", endpoint)
		status := status(endpoint, retryCount)
		healthStatuses[endpoint] = status
	}

}

func main() {
	for true {
		healthCheck()
		time.Sleep(60 * time.Second)
		log.Printf("Overall health status %v", healthStatuses)
	}

}

package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// A health endpoint should return status code 200.
func isHealthy(status int) bool {
	return status == http.StatusOK
}

func main() {
	url := "http://localhost:8080"

	// Use a different URL when one is provided.
	if len(os.Args) > 1 {
		url = os.Args[1]
	}

	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(url)

	if err != nil {
		fmt.Println("Connection failed:", err)
		os.Exit(1)
	}

	response.Body.Close()

	if isHealthy(response.StatusCode) {
		fmt.Println("Service is healthy")
	} else {
		fmt.Println("Service is unhealthy. Status:", response.StatusCode)
		os.Exit(1)
	}
}

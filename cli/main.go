package main

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"golang.org/x/term"
)

type CheckResponse struct {
	Score    int      `json:"score"`
	Strength string   `json:"strength"`
	Feedback []string `json:"feedback"`
}

var defaultClient = &http.Client{Timeout: 10 * time.Second}

func Get[T any](url string) (T, error) {
	var result T

	resp, err := defaultClient.Get(url)
	if err != nil {
		return result, fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("GET %s: unexpected status %d", url, resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("GET %s: decode response: %w", url, err)
	}

	return result, nil
}

var URL = "http://localhost:8080/api/v1/check"

func main() {
	fmt.Print("Enter password: ")
	raw, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		log.Fatalf("failed to read password: %v", err)
	}
	fmt.Println()

	hash := sha1.Sum(raw)
	hashedPassword := fmt.Sprintf("%X", hash)

	partial_password := hashedPassword[:5]
	endpoint := fmt.Sprintf("%s?password=%s", URL, partial_password)
	resp, err := Get[CheckResponse](endpoint)
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	fmt.Println(resp.Strength)
}

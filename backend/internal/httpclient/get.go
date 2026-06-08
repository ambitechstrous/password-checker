package httpclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var defaultClient = &http.Client{Timeout: 10 * time.Second}

// Get fetches the given URL and deserializes the JSON response into target.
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

package repelio

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func NewClient(apiKey string, baseUrl string) *Request {
	return &Request{
		APIKey:  apiKey,
		BaseUrl: baseUrl,
	}
}

// Post sends a POST request to the specified endpoint with the given payload.
func (c *Request) Post(endpoint string, payload interface{}) (*http.Response, error) {
	url := c.BaseUrl + endpoint

	// Convert payload to JSON
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	client := http.DefaultClient
	return client.Do(req)
}

// Get sends a get request the specified endpoint
func (c *Request) Get(endpoint string) (*http.Response, error) {
	url := c.BaseUrl + endpoint
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	client := http.DefaultClient
	return client.Do(req)
}

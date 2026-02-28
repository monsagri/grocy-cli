package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

func New(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) doRequest(method, path string, body any) ([]byte, int, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshalling request body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	url := c.BaseURL + path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("GROCY-API-KEY", c.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("reading response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

func (c *Client) Get(path string, result any) error {
	body, status, err := c.doRequest("GET", path, nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(body, status)
	}
	if result != nil {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("decoding response: %w\nBody: %s", err, string(body))
		}
	}
	return nil
}

func (c *Client) Post(path string, payload any, result any) error {
	body, status, err := c.doRequest("POST", path, payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(body, status)
	}
	if result != nil && len(body) > 0 {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("decoding response: %w\nBody: %s", err, string(body))
		}
	}
	return nil
}

func (c *Client) Put(path string, payload any) error {
	body, status, err := c.doRequest("PUT", path, payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(body, status)
	}
	return nil
}

func (c *Client) Delete(path string) error {
	body, status, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(body, status)
	}
	return nil
}

// GetRaw returns the raw response body and status code.
func (c *Client) GetRaw(path string) ([]byte, int, error) {
	return c.doRequest("GET", path, nil)
}

func parseError(body []byte, status int) error {
	var grocyErr GrocyError
	if err := json.Unmarshal(body, &grocyErr); err == nil && grocyErr.ErrorMessage != "" {
		return fmt.Errorf("API error (HTTP %d): %s", status, grocyErr.ErrorMessage)
	}
	return fmt.Errorf("API error (HTTP %d): %s", status, string(body))
}

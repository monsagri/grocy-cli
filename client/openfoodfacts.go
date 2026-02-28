package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const openFoodFactsBaseURL = "https://world.openfoodfacts.org"

func SearchOpenFoodFacts(query string, pageSize int) (*OpenFoodFactsSearchResponse, error) {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	params := url.Values{}
	params.Set("search_terms", query)
	params.Set("search_simple", "1")
	params.Set("action", "process")
	params.Set("json", "1")
	params.Set("page_size", fmt.Sprintf("%d", pageSize))

	reqURL := fmt.Sprintf("%s/cgi/search.pl?%s", openFoodFactsBaseURL, params.Encode())

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "grocy-cli")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenFoodFacts search failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("OpenFoodFacts API error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	var result OpenFoodFactsSearchResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding OpenFoodFacts response: %w", err)
	}

	return &result, nil
}

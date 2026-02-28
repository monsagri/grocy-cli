package client

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// ExternalBarcodeLookup looks up a barcode via the configured plugin (e.g. OpenFoodFacts).
// If add is true, the product is automatically created in Grocy.
func (c *Client) ExternalBarcodeLookup(barcode string, add bool) (*ExternalBarcodeLookupResponse, error) {
	path := fmt.Sprintf("/stock/barcodes/external-lookup/%s", url.PathEscape(barcode))
	if add {
		path += "?add=true"
	}

	body, status, err := c.GetRaw(path)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(body, status)
	}

	// The API returns null when nothing is found
	if string(body) == "null" || string(body) == "" {
		return nil, fmt.Errorf("no results found for barcode %s", barcode)
	}

	var result ExternalBarcodeLookupResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decoding barcode lookup response: %w\nBody: %s", err, string(body))
	}
	return &result, nil
}

package client

import (
	"encoding/json"
	"fmt"
)

// ListObjects returns all objects of a given entity as raw JSON array.
func (c *Client) ListObjects(entity string) ([]json.RawMessage, error) {
	var result []json.RawMessage
	if err := c.Get(fmt.Sprintf("/objects/%s", entity), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetObject returns a single object by entity and ID.
func (c *Client) GetObject(entity string, id int) (json.RawMessage, error) {
	var result json.RawMessage
	if err := c.Get(fmt.Sprintf("/objects/%s/%d", entity, id), &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateObject creates a new object and returns the created object ID.
func (c *Client) CreateObject(entity string, payload any) (string, error) {
	var result CreatedObjectResponse
	if err := c.Post(fmt.Sprintf("/objects/%s", entity), payload, &result); err != nil {
		return "", err
	}
	return result.CreatedObjectID, nil
}

// EditObject updates an object by entity and ID.
func (c *Client) EditObject(entity string, id int, payload any) error {
	return c.Put(fmt.Sprintf("/objects/%s/%d", entity, id), payload)
}

// DeleteObject deletes an object by entity and ID.
func (c *Client) DeleteObject(entity string, id int) error {
	return c.Delete(fmt.Sprintf("/objects/%s/%d", entity, id))
}

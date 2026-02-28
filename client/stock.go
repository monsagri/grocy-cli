package client

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// ListStock returns all products currently in stock.
func (c *Client) ListStock() ([]StockEntry, error) {
	var result []StockEntry
	if err := c.Get("/stock", &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetProductDetails returns full details for a product by ID.
func (c *Client) GetProductDetails(productID int) (*ProductDetailsResponse, error) {
	var result ProductDetailsResponse
	if err := c.Get(fmt.Sprintf("/stock/products/%d", productID), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetProductByBarcode returns product details by barcode.
func (c *Client) GetProductByBarcode(barcode string) (*ProductDetailsResponse, error) {
	var result ProductDetailsResponse
	if err := c.Get(fmt.Sprintf("/stock/products/by-barcode/%s", url.PathEscape(barcode)), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddStock adds the given amount of a product to stock.
func (c *Client) AddStock(productID int, req StockAddRequest) ([]StockLogEntry, error) {
	var result []StockLogEntry
	if err := c.Post(fmt.Sprintf("/stock/products/%d/add", productID), req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddStockByBarcode adds stock for a product identified by barcode.
func (c *Client) AddStockByBarcode(barcode string, req StockAddRequest) ([]StockLogEntry, error) {
	var result []StockLogEntry
	if err := c.Post(fmt.Sprintf("/stock/products/by-barcode/%s/add", url.PathEscape(barcode)), req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ConsumeStock removes the given amount of a product from stock.
func (c *Client) ConsumeStock(productID int, req StockConsumeRequest) ([]StockLogEntry, error) {
	var result []StockLogEntry
	if err := c.Post(fmt.Sprintf("/stock/products/%d/consume", productID), req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// TransferStock moves stock between locations.
func (c *Client) TransferStock(productID int, req StockTransferRequest) ([]StockLogEntry, error) {
	var result []StockLogEntry
	if err := c.Post(fmt.Sprintf("/stock/products/%d/transfer", productID), req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// InventoryStock sets the stock amount for a product.
func (c *Client) InventoryStock(productID int, req json.RawMessage) ([]StockLogEntry, error) {
	var result []StockLogEntry
	if err := c.Post(fmt.Sprintf("/stock/products/%d/inventory", productID), req, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetVolatileStock returns products that are due soon, overdue, expired, or missing.
func (c *Client) GetVolatileStock() (json.RawMessage, error) {
	var result json.RawMessage
	if err := c.Get("/stock/volatile", &result); err != nil {
		return nil, err
	}
	return result, nil
}

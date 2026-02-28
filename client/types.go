package client

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Location struct {
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	IsFreezer   int    `json:"is_freezer,omitempty"`
	Active      int    `json:"active,omitempty"`
}

type QuantityUnit struct {
	ID         int    `json:"id,omitempty"`
	Name       string `json:"name"`
	NamePlural string `json:"name_plural,omitempty"`
	Active     int    `json:"active,omitempty"`
}

type Product struct {
	ID                 int    `json:"id,omitempty"`
	Name               string `json:"name"`
	Description        string `json:"description,omitempty"`
	LocationID         int    `json:"location_id,omitempty"`
	ProductGroupID     *int   `json:"product_group_id,omitempty"`
	QuIDPurchase       int    `json:"qu_id_purchase,omitempty"`
	QuIDStock          int    `json:"qu_id_stock,omitempty"`
	QuIDConsume        int    `json:"qu_id_consume,omitempty"`
	QuIDPrice          int    `json:"qu_id_price,omitempty"`
	ShoppingLocationID *int   `json:"shopping_location_id,omitempty"`
	MinStockAmount     int    `json:"min_stock_amount,omitempty"`
	PictureFileName    string `json:"picture_file_name,omitempty"`
	Active             int    `json:"active,omitempty"`
}

type ProductBarcode struct {
	ID                 int     `json:"id,omitempty"`
	ProductID          int     `json:"product_id"`
	Barcode            string  `json:"barcode"`
	QuID               *int    `json:"qu_id,omitempty"`
	ShoppingLocationID *int    `json:"shopping_location_id,omitempty"`
	Amount             float64 `json:"amount,omitempty"`
	LastPrice          float64 `json:"last_price,omitempty"`
	Note               string  `json:"note,omitempty"`
}

type ShoppingLocation struct {
	ID          int    `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Active      int    `json:"active,omitempty"`
}

type StockEntry struct {
	Product        Product  `json:"product"`
	Amount         float64  `json:"amount"`
	StockValue     float64  `json:"stock_value"`
	NextDueDate    string   `json:"next_due_date"`
	ProductID      int      `json:"product_id"`
	AmountOpened   float64  `json:"amount_opened"`
	IsAggregated   int      `json:"is_aggregated_amount"`
	BestBeforeDate string   `json:"best_before_date"`
	Location       Location `json:"location"`
}

type StockAddRequest struct {
	Amount             float64 `json:"amount"`
	BestBeforeDate     string  `json:"best_before_date,omitempty"`
	TransactionType    string  `json:"transaction_type,omitempty"`
	Price              float64 `json:"price,omitempty"`
	LocationID         int     `json:"location_id,omitempty"`
	ShoppingLocationID int     `json:"shopping_location_id,omitempty"`
	Note               string  `json:"note,omitempty"`
}

type StockConsumeRequest struct {
	Amount          float64 `json:"amount"`
	TransactionType string  `json:"transaction_type,omitempty"`
	Spoiled         int     `json:"spoiled,omitempty"`
	LocationID      int     `json:"location_id,omitempty"`
}

type StockTransferRequest struct {
	Amount         float64 `json:"amount"`
	LocationIDFrom int     `json:"location_id_from"`
	LocationIDTo   int     `json:"location_id_to"`
}

type ExternalBarcodeLookupResponse struct {
	Name                      string   `json:"name"`
	LocationID                int      `json:"location_id"`
	QuIDPurchase              int      `json:"qu_id_purchase"`
	QuIDStock                 int      `json:"qu_id_stock"`
	QuFactorPurchaseToStock   int      `json:"qu_factor_purchase_to_stock"`
	Barcode                   string   `json:"barcode"`
	ID                        FlexInt  `json:"id,omitempty"`
}

// FlexInt handles JSON values that may be either a number or a string-encoded number.
// The Grocy API returns some IDs as strings (e.g. "29" instead of 29).
type FlexInt int

func (fi *FlexInt) UnmarshalJSON(data []byte) error {
	// Try as int first
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*fi = FlexInt(n)
		return nil
	}
	// Try as string
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		if s == "" {
			*fi = 0
			return nil
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("FlexInt: cannot parse %q as int", s)
		}
		*fi = FlexInt(n)
		return nil
	}
	return fmt.Errorf("FlexInt: cannot unmarshal %s", string(data))
}

type ProductDetailsResponse struct {
	Product         Product         `json:"product"`
	ProductBarcodes []ProductBarcode `json:"product_barcodes"`
	StockAmount     float64         `json:"stock_amount"`
	NextDueDate     string          `json:"next_due_date"`
	LastPrice       float64         `json:"last_price"`
	AvgPrice        float64         `json:"avg_price"`
	LastPurchased   string          `json:"last_purchased"`
	LastUsed        string          `json:"last_used"`
	Location        Location        `json:"location"`
}

type StockLogEntry struct {
	ID              int     `json:"id"`
	ProductID       int     `json:"product_id"`
	Amount          float64 `json:"amount"`
	BestBeforeDate  string  `json:"best_before_date"`
	TransactionType string  `json:"transaction_type"`
	Price           float64 `json:"price"`
	TransactionID   string  `json:"transaction_id"`
	StockID         string  `json:"stock_id"`
}

type GrocyError struct {
	ErrorMessage string `json:"error_message"`
}

type CreatedObjectResponse struct {
	CreatedObjectID string `json:"created_object_id"`
}

type ShoppingListItem struct {
	ID                 int     `json:"id,omitempty"`
	ProductID          *int    `json:"product_id,omitempty"`
	Note               string  `json:"note,omitempty"`
	Amount             float64 `json:"amount,omitempty"`
	ShoppingListID     int     `json:"shopping_list_id,omitempty"`
	Done               int     `json:"done,omitempty"`
	QuID               *int    `json:"qu_id,omitempty"`
}

type OpenFoodFactsProduct struct {
	Code            string `json:"code"`
	ProductName     string `json:"product_name"`
	Brands          string `json:"brands"`
	Categories      string `json:"categories"`
	NutriscoreGrade string `json:"nutriscore_grade"`
}

type OpenFoodFactsSearchResponse struct {
	Count    int                    `json:"count"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
	Products []OpenFoodFactsProduct `json:"products"`
}

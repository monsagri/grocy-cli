package cmd

import (
	"encoding/json"
	"fmt"

	"grocy-cli/client"

	"github.com/spf13/cobra"
)

var productsCmd = &cobra.Command{
	Use:   "products",
	Short: "Manage products",
	Long:  `Manage product definitions in Grocy. Products must be created before stock can be tracked.`,
}

var productsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all products",
	Example: `  grocy-cli products list
  grocy-cli products list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := grocyClient.ListObjects("products")
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(raw)
		}
		var products []client.Product
		for _, r := range raw {
			var p client.Product
			if err := json.Unmarshal(r, &p); err != nil {
				return err
			}
			products = append(products, p)
		}
		fmt.Printf("%-4s %-50s %-8s %-10s\n", "ID", "Name", "LocID", "ShopLocID")
		for _, p := range products {
			shopLocID := ""
			if p.ShoppingLocationID != nil {
				shopLocID = fmt.Sprintf("%d", *p.ShoppingLocationID)
			}
			fmt.Printf("%-4d %-50s %-8d %-10s\n", p.ID, p.Name, p.LocationID, shopLocID)
		}
		return nil
	},
}

var productsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new product",
	Long: `Create a new product in Grocy. Requires a name and default location.
Quantity unit IDs default to 2 (Piece) if not specified.`,
	Example: `  grocy-cli products create --name "Basmati Rice" --location-id 6
  grocy-cli products create --name "Milk" --location-id 2 --shopping-location-id 2`,
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		locID, _ := cmd.Flags().GetInt("location-id")
		quPurchase, _ := cmd.Flags().GetInt("qu-id-purchase")
		quStock, _ := cmd.Flags().GetInt("qu-id-stock")
		shopLocID, _ := cmd.Flags().GetInt("shopping-location-id")
		desc, _ := cmd.Flags().GetString("description")

		payload := map[string]any{
			"name":           name,
			"location_id":    locID,
			"qu_id_purchase": quPurchase,
			"qu_id_stock":    quStock,
			"qu_id_consume":  quStock,
			"qu_id_price":    quPurchase,
		}
		if desc != "" {
			payload["description"] = desc
		}
		if shopLocID > 0 {
			payload["shopping_location_id"] = shopLocID
		}

		id, err := grocyClient.CreateObject("products", payload)
		if err != nil {
			return err
		}
		fmt.Printf("Created product with ID: %s\n", id)
		return nil
	},
}

var productsGetCmd = &cobra.Command{
	Use:     "get <id>",
	Short:   "Get product details by ID",
	Long:    `Get full product details including stock amount, barcodes, and location.`,
	Example: `  grocy-cli products get 1`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		details, err := grocyClient.GetProductDetails(id)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(details)
		}
		p := details.Product
		fmt.Printf("ID:           %d\n", p.ID)
		fmt.Printf("Name:         %s\n", p.Name)
		fmt.Printf("Description:  %s\n", p.Description)
		fmt.Printf("Location ID:  %d\n", p.LocationID)
		fmt.Printf("Stock Amount: %.0f\n", details.StockAmount)
		fmt.Printf("Next Due:     %s\n", details.NextDueDate)
		if len(details.ProductBarcodes) > 0 {
			fmt.Println("Barcodes:")
			for _, b := range details.ProductBarcodes {
				fmt.Printf("  - %s\n", b.Barcode)
			}
		}
		return nil
	},
}

var productsEditCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Edit a product",
	Long:  `Edit one or more fields of an existing product. Only specified flags are updated.`,
	Example: `  grocy-cli products edit 1 --name "New Name"
  grocy-cli products edit 3 --location-id 6 --shopping-location-id 2`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseIntArg(args[0])
		if err != nil {
			return err
		}

		payload := make(map[string]any)
		if cmd.Flags().Changed("name") {
			v, _ := cmd.Flags().GetString("name")
			payload["name"] = v
		}
		if cmd.Flags().Changed("location-id") {
			v, _ := cmd.Flags().GetInt("location-id")
			payload["location_id"] = v
		}
		if cmd.Flags().Changed("shopping-location-id") {
			v, _ := cmd.Flags().GetInt("shopping-location-id")
			payload["shopping_location_id"] = v
		}
		if cmd.Flags().Changed("description") {
			v, _ := cmd.Flags().GetString("description")
			payload["description"] = v
		}

		if len(payload) == 0 {
			return fmt.Errorf("no fields to update - specify at least one flag")
		}

		if err := grocyClient.EditObject("products", id, payload); err != nil {
			return err
		}
		fmt.Printf("Updated product %d\n", id)
		return nil
	},
}

var productsDeleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Short:   "Delete a product by ID",
	Example: `  grocy-cli products delete 5`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		if err := grocyClient.DeleteObject("products", id); err != nil {
			return err
		}
		fmt.Printf("Deleted product %d\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(productsCmd)
	productsCmd.AddCommand(productsListCmd)
	productsCmd.AddCommand(productsCreateCmd)
	productsCmd.AddCommand(productsGetCmd)
	productsCmd.AddCommand(productsEditCmd)
	productsCmd.AddCommand(productsDeleteCmd)

	productsCreateCmd.Flags().String("name", "", "Product name")
	productsCreateCmd.Flags().Int("location-id", 0, "Default location ID")
	productsCreateCmd.Flags().Int("qu-id-purchase", 2, "Purchase quantity unit ID (default: Piece)")
	productsCreateCmd.Flags().Int("qu-id-stock", 2, "Stock quantity unit ID (default: Piece)")
	productsCreateCmd.Flags().Int("shopping-location-id", 0, "Shopping location ID")
	productsCreateCmd.Flags().String("description", "", "Product description")
	_ = productsCreateCmd.MarkFlagRequired("name")
	_ = productsCreateCmd.MarkFlagRequired("location-id")

	productsEditCmd.Flags().String("name", "", "Product name")
	productsEditCmd.Flags().Int("location-id", 0, "Default location ID")
	productsEditCmd.Flags().Int("shopping-location-id", 0, "Shopping location ID")
	productsEditCmd.Flags().String("description", "", "Product description")
}

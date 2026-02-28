package cmd

import (
	"encoding/json"
	"fmt"

	"grocy-cli/client"

	"github.com/spf13/cobra"
)

var barcodesCmd = &cobra.Command{
	Use:   "barcodes",
	Short: "Manage product barcodes and external lookup",
	Long: `Manage product barcodes and look up barcodes via external plugins.

When the OpenFoodFacts plugin is configured in Grocy, the lookup
command can search for products by EAN/UPC barcode and optionally
create them automatically.`,
}

var barcodesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all product barcodes",
	Example: `  grocy-cli barcodes list
  grocy-cli barcodes list --product-id 3`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := grocyClient.ListObjects("product_barcodes")
		if err != nil {
			return err
		}

		productFilter, _ := cmd.Flags().GetInt("product-id")

		var barcodes []client.ProductBarcode
		for _, r := range raw {
			var b client.ProductBarcode
			if err := json.Unmarshal(r, &b); err != nil {
				return err
			}
			if productFilter > 0 && b.ProductID != productFilter {
				continue
			}
			barcodes = append(barcodes, b)
		}

		if jsonOutput {
			return printJSON(barcodes)
		}
		fmt.Printf("%-4s %-10s %-30s %s\n", "ID", "ProductID", "Barcode", "Note")
		for _, b := range barcodes {
			fmt.Printf("%-4d %-10d %-30s %s\n", b.ID, b.ProductID, b.Barcode, b.Note)
		}
		return nil
	},
}

var barcodesLookupCmd = &cobra.Command{
	Use:   "lookup <barcode>",
	Short: "Look up a barcode via external plugin (e.g. OpenFoodFacts)",
	Long: `Query the configured barcode lookup plugin (typically OpenFoodFacts)
for product information. Use --add to automatically create the product
in Grocy from the lookup results.`,
	Example: `  grocy-cli barcodes lookup 5000112637922
  grocy-cli barcodes lookup 5000112637922 --add`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		barcode := args[0]
		add, _ := cmd.Flags().GetBool("add")

		result, err := grocyClient.ExternalBarcodeLookup(barcode, add)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(result)
		}

		fmt.Printf("Name:       %s\n", result.Name)
		fmt.Printf("Barcode:    %s\n", result.Barcode)
		if int(result.ID) > 0 {
			fmt.Printf("Product ID: %d (added to Grocy)\n", int(result.ID))
		}
		fmt.Printf("Location ID:  %d\n", result.LocationID)
		fmt.Printf("QU Purchase:  %d\n", result.QuIDPurchase)
		fmt.Printf("QU Stock:     %d\n", result.QuIDStock)
		return nil
	},
}

var barcodesAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a barcode to a product",
	Example: `  grocy-cli barcodes add --product-id 5 --barcode "5000112637922"
  grocy-cli barcodes add --product-id 5 --barcode "5000112637922" --last-price 2.50`,
	RunE: func(cmd *cobra.Command, args []string) error {
		productID, _ := cmd.Flags().GetInt("product-id")
		barcode, _ := cmd.Flags().GetString("barcode")
		shopLocID, _ := cmd.Flags().GetInt("shopping-location-id")
		lastPrice, _ := cmd.Flags().GetFloat64("last-price")
		note, _ := cmd.Flags().GetString("note")

		payload := client.ProductBarcode{
			ProductID: productID,
			Barcode:   barcode,
		}
		if shopLocID > 0 {
			payload.ShoppingLocationID = &shopLocID
		}
		if lastPrice > 0 {
			payload.LastPrice = lastPrice
		}
		if note != "" {
			payload.Note = note
		}

		id, err := grocyClient.CreateObject("product_barcodes", payload)
		if err != nil {
			return err
		}
		fmt.Printf("Created barcode entry with ID: %s\n", id)
		return nil
	},
}

var barcodesDeleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Short:   "Delete a barcode entry by ID",
	Example: `  grocy-cli barcodes delete 3`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		if err := grocyClient.DeleteObject("product_barcodes", id); err != nil {
			return err
		}
		fmt.Printf("Deleted barcode entry %d\n", id)
		return nil
	},
}

var barcodesSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search OpenFoodFacts by product name",
	Long: `Search the OpenFoodFacts database by product name. Results include
the barcode, product name, brand, category, and Nutri-Score.

To add a found product to Grocy, copy its barcode and run:
  grocy-cli barcodes lookup <barcode> --add`,
	Example: `  grocy-cli barcodes search "nutella"
  grocy-cli barcodes search "organic oat milk" --page-size 20`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		pageSize, _ := cmd.Flags().GetInt("page-size")

		result, err := client.SearchOpenFoodFacts(query, pageSize)
		if err != nil {
			return err
		}

		if len(result.Products) == 0 {
			fmt.Println("No products found.")
			return nil
		}

		if jsonOutput {
			return printJSON(result)
		}

		fmt.Printf("Found %d results (showing %d):\n\n", result.Count, len(result.Products))
		fmt.Printf("%-15s %-40s %-20s %-25s %s\n", "Barcode", "Name", "Brand", "Category", "Nutri")
		for _, p := range result.Products {
			name := truncate(p.ProductName, 40)
			brand := truncate(p.Brands, 20)
			category := truncate(p.Categories, 25)
			nutri := p.NutriscoreGrade
			if nutri == "" {
				nutri = "-"
			}
			fmt.Printf("%-15s %-40s %-20s %-25s %s\n", p.Code, name, brand, category, nutri)
		}

		fmt.Printf("\nTo add a product to Grocy: grocy-cli barcodes lookup <barcode> --add\n")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(barcodesCmd)
	barcodesCmd.AddCommand(barcodesListCmd)
	barcodesCmd.AddCommand(barcodesLookupCmd)
	barcodesCmd.AddCommand(barcodesAddCmd)
	barcodesCmd.AddCommand(barcodesDeleteCmd)
	barcodesCmd.AddCommand(barcodesSearchCmd)

	barcodesListCmd.Flags().Int("product-id", 0, "Filter by product ID")

	barcodesLookupCmd.Flags().Bool("add", false, "Automatically add the product to Grocy")

	barcodesSearchCmd.Flags().Int("page-size", 10, "Number of results to return")

	barcodesAddCmd.Flags().Int("product-id", 0, "Product ID")
	barcodesAddCmd.Flags().String("barcode", "", "Barcode value")
	barcodesAddCmd.Flags().Int("shopping-location-id", 0, "Shopping location ID")
	barcodesAddCmd.Flags().Float64("last-price", 0, "Last price")
	barcodesAddCmd.Flags().String("note", "", "Note")
	_ = barcodesAddCmd.MarkFlagRequired("product-id")
	_ = barcodesAddCmd.MarkFlagRequired("barcode")
}

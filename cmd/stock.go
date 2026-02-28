package cmd

import (
	"fmt"

	"grocy-cli/client"

	"github.com/spf13/cobra"
)

var stockCmd = &cobra.Command{
	Use:   "stock",
	Short: "Manage stock levels",
	Long:  `Track stock levels by adding purchases, consuming items, and transferring between locations.`,
}

var stockListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all products currently in stock",
	Example: `  grocy-cli stock list
  grocy-cli stock list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		entries, err := grocyClient.ListStock()
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(entries)
		}
		fmt.Printf("%-4s %-45s %8s %12s\n", "ID", "Product", "Amount", "Next Due")
		for _, e := range entries {
			fmt.Printf("%-4d %-45s %8.0f %12s\n", e.Product.ID, e.Product.Name, e.StockAmount, e.NextDueDate)
		}
		return nil
	},
}

var stockAddCmd = &cobra.Command{
	Use:   "add <product-id>",
	Short: "Add stock for a product",
	Long: `Record a purchase by adding stock for a product. The amount defaults to 1.
Use --best-before to set the due date and --price for the unit price.`,
	Example: `  grocy-cli stock add 5 --amount 2 --best-before 2026-03-06 --price 1.50
  grocy-cli stock add 12 --best-before 2026-04-01 --shopping-location-id 2`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		productID, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		amount, _ := cmd.Flags().GetFloat64("amount")
		bestBefore, _ := cmd.Flags().GetString("best-before")
		price, _ := cmd.Flags().GetFloat64("price")
		locID, _ := cmd.Flags().GetInt("location-id")
		shopLocID, _ := cmd.Flags().GetInt("shopping-location-id")

		req := client.StockAddRequest{
			Amount:          amount,
			TransactionType: "purchase",
		}
		if bestBefore != "" {
			req.BestBeforeDate = bestBefore
		}
		if price > 0 {
			req.Price = price
		}
		if locID > 0 {
			req.LocationID = locID
		}
		if shopLocID > 0 {
			req.ShoppingLocationID = shopLocID
		}

		entries, err := grocyClient.AddStock(productID, req)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(entries)
		}
		fmt.Printf("Added %.0f of product %d to stock (%d stock entries created)\n", amount, productID, len(entries))
		return nil
	},
}

var stockConsumeCmd = &cobra.Command{
	Use:   "consume <product-id>",
	Short: "Consume stock of a product",
	Long:  `Remove stock by consuming the given amount. Use --spoiled to mark the consumption as spoiled.`,
	Example: `  grocy-cli stock consume 5 --amount 1
  grocy-cli stock consume 5 --amount 1 --spoiled`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		productID, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		amount, _ := cmd.Flags().GetFloat64("amount")
		spoiled, _ := cmd.Flags().GetBool("spoiled")
		locID, _ := cmd.Flags().GetInt("location-id")

		req := client.StockConsumeRequest{
			Amount:          amount,
			TransactionType: "consume",
		}
		if spoiled {
			req.Spoiled = 1
		}
		if locID > 0 {
			req.LocationID = locID
		}

		entries, err := grocyClient.ConsumeStock(productID, req)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(entries)
		}
		fmt.Printf("Consumed %.0f of product %d\n", amount, productID)
		return nil
	},
}

var stockTransferCmd = &cobra.Command{
	Use:   "transfer <product-id>",
	Short: "Transfer stock between locations",
	Example: `  grocy-cli stock transfer 5 --amount 1 --from 2 --to 3`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		productID, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		amount, _ := cmd.Flags().GetFloat64("amount")
		from, _ := cmd.Flags().GetInt("from")
		to, _ := cmd.Flags().GetInt("to")

		req := client.StockTransferRequest{
			Amount:         amount,
			LocationIDFrom: from,
			LocationIDTo:   to,
		}

		entries, err := grocyClient.TransferStock(productID, req)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(entries)
		}
		fmt.Printf("Transferred %.0f of product %d from location %d to %d\n", amount, productID, from, to)
		return nil
	},
}

var stockVolatileCmd = &cobra.Command{
	Use:   "volatile",
	Short: "Show products that are due soon, overdue, expired, or missing",
	Long:  `Returns products grouped by status: due soon, overdue, expired, and below minimum stock.`,
	Example: `  grocy-cli stock volatile`,
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := grocyClient.GetVolatileStock()
		if err != nil {
			return err
		}
		return printJSON(result)
	},
}

func init() {
	rootCmd.AddCommand(stockCmd)
	stockCmd.AddCommand(stockListCmd)
	stockCmd.AddCommand(stockAddCmd)
	stockCmd.AddCommand(stockConsumeCmd)
	stockCmd.AddCommand(stockTransferCmd)
	stockCmd.AddCommand(stockVolatileCmd)

	stockAddCmd.Flags().Float64("amount", 1, "Amount to add")
	stockAddCmd.Flags().String("best-before", "", "Best before date (YYYY-MM-DD)")
	stockAddCmd.Flags().Float64("price", 0, "Price per stock quantity unit")
	stockAddCmd.Flags().Int("location-id", 0, "Override location (default: product's default)")
	stockAddCmd.Flags().Int("shopping-location-id", 0, "Store where purchased")

	stockConsumeCmd.Flags().Float64("amount", 1, "Amount to consume")
	stockConsumeCmd.Flags().Bool("spoiled", false, "Mark as spoiled")
	stockConsumeCmd.Flags().Int("location-id", 0, "Consume from specific location")

	stockTransferCmd.Flags().Float64("amount", 1, "Amount to transfer")
	stockTransferCmd.Flags().Int("from", 0, "Source location ID")
	stockTransferCmd.Flags().Int("to", 0, "Destination location ID")
	_ = stockTransferCmd.MarkFlagRequired("from")
	_ = stockTransferCmd.MarkFlagRequired("to")
}

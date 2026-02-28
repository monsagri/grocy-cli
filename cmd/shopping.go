package cmd

import (
	"encoding/json"
	"fmt"

	"grocy-cli/client"

	"github.com/spf13/cobra"
)

var shoppingLocationsCmd = &cobra.Command{
	Use:     "shopping-locations",
	Aliases: []string{"shops"},
	Short:   "Manage shopping locations (stores)",
	Long:    `Manage stores where products are purchased (e.g. Ocado, Aldi, Amazon).`,
}

var shoppingLocationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all shopping locations",
	Example: `  grocy-cli shopping-locations list
  grocy-cli shops list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := grocyClient.ListObjects("shopping_locations")
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(raw)
		}
		var locs []client.ShoppingLocation
		for _, r := range raw {
			var l client.ShoppingLocation
			if err := json.Unmarshal(r, &l); err != nil {
				return err
			}
			locs = append(locs, l)
		}
		fmt.Printf("%-4s %-20s %s\n", "ID", "Name", "Description")
		for _, l := range locs {
			fmt.Printf("%-4d %-20s %s\n", l.ID, l.Name, l.Description)
		}
		return nil
	},
}

var shoppingLocationsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new shopping location",
	Example: `  grocy-cli shopping-locations create --name "Tesco"
  grocy-cli shops create --name "Waitrose" --description "Online orders"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		desc, _ := cmd.Flags().GetString("description")

		payload := client.ShoppingLocation{
			Name:        name,
			Description: desc,
		}

		id, err := grocyClient.CreateObject("shopping_locations", payload)
		if err != nil {
			return err
		}
		fmt.Printf("Created shopping location with ID: %s\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(shoppingLocationsCmd)
	shoppingLocationsCmd.AddCommand(shoppingLocationsListCmd)
	shoppingLocationsCmd.AddCommand(shoppingLocationsCreateCmd)

	shoppingLocationsCreateCmd.Flags().String("name", "", "Shopping location name")
	shoppingLocationsCreateCmd.Flags().String("description", "", "Description")
	_ = shoppingLocationsCreateCmd.MarkFlagRequired("name")
}

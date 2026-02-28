package cmd

import (
	"encoding/json"
	"fmt"

	"grocy-cli/client"

	"github.com/spf13/cobra"
)

var quantityUnitsCmd = &cobra.Command{
	Use:     "quantity-units",
	Aliases: []string{"qu"},
	Short:   "Manage quantity units",
	Long:    `Manage quantity units used for tracking stock (e.g. Piece, Pack, Bottle).`,
}

var quListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all quantity units",
	Example: `  grocy-cli quantity-units list
  grocy-cli qu list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := grocyClient.ListObjects("quantity_units")
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(raw)
		}
		var units []client.QuantityUnit
		for _, r := range raw {
			var u client.QuantityUnit
			if err := json.Unmarshal(r, &u); err != nil {
				return err
			}
			units = append(units, u)
		}
		fmt.Printf("%-4s %-20s %s\n", "ID", "Name", "Plural")
		for _, u := range units {
			fmt.Printf("%-4d %-20s %s\n", u.ID, u.Name, u.NamePlural)
		}
		return nil
	},
}

var quCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new quantity unit",
	Example: `  grocy-cli quantity-units create --name "Bottle" --name-plural "Bottles"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		plural, _ := cmd.Flags().GetString("name-plural")

		payload := client.QuantityUnit{
			Name:       name,
			NamePlural: plural,
		}

		id, err := grocyClient.CreateObject("quantity_units", payload)
		if err != nil {
			return err
		}
		fmt.Printf("Created quantity unit with ID: %s\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(quantityUnitsCmd)
	quantityUnitsCmd.AddCommand(quListCmd)
	quantityUnitsCmd.AddCommand(quCreateCmd)

	quCreateCmd.Flags().String("name", "", "Quantity unit name")
	quCreateCmd.Flags().String("name-plural", "", "Quantity unit plural name")
	_ = quCreateCmd.MarkFlagRequired("name")
}

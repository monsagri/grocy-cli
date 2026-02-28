package cmd

import (
	"encoding/json"
	"fmt"

	"grocy-cli/client"

	"github.com/spf13/cobra"
)

var locationsCmd = &cobra.Command{
	Use:   "locations",
	Short: "Manage storage locations",
	Long:  `Manage storage locations in Grocy (e.g. Fridge, Freezer, Pantry).`,
}

var locationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all locations",
	Example: `  grocy-cli locations list
  grocy-cli locations list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := grocyClient.ListObjects("locations")
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(raw)
		}
		var locations []client.Location
		for _, r := range raw {
			var l client.Location
			if err := json.Unmarshal(r, &l); err != nil {
				return err
			}
			locations = append(locations, l)
		}
		fmt.Printf("%-4s %-20s %-30s %s\n", "ID", "Name", "Description", "Freezer")
		for _, l := range locations {
			freezer := ""
			if l.IsFreezer == 1 {
				freezer = "Yes"
			}
			fmt.Printf("%-4d %-20s %-30s %s\n", l.ID, l.Name, l.Description, freezer)
		}
		return nil
	},
}

var locationsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new location",
	Example: `  grocy-cli locations create --name "Pantry" --description "Dry goods"
  grocy-cli locations create --name "Freezer" --freezer`,
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		desc, _ := cmd.Flags().GetString("description")
		freezer, _ := cmd.Flags().GetBool("freezer")

		payload := client.Location{
			Name:        name,
			Description: desc,
		}
		if freezer {
			payload.IsFreezer = 1
		}

		id, err := grocyClient.CreateObject("locations", payload)
		if err != nil {
			return err
		}
		fmt.Printf("Created location with ID: %s\n", id)
		return nil
	},
}

var locationsGetCmd = &cobra.Command{
	Use:     "get <id>",
	Short:   "Get a location by ID",
	Example: `  grocy-cli locations get 2`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		raw, err := grocyClient.GetObject("locations", id)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(raw)
		}
		var l client.Location
		if err := json.Unmarshal(raw, &l); err != nil {
			return err
		}
		fmt.Printf("ID:          %d\n", l.ID)
		fmt.Printf("Name:        %s\n", l.Name)
		fmt.Printf("Description: %s\n", l.Description)
		fmt.Printf("Freezer:     %v\n", l.IsFreezer == 1)
		return nil
	},
}

var locationsDeleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Short:   "Delete a location by ID",
	Example: `  grocy-cli locations delete 5`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseIntArg(args[0])
		if err != nil {
			return err
		}
		if err := grocyClient.DeleteObject("locations", id); err != nil {
			return err
		}
		fmt.Printf("Deleted location %d\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(locationsCmd)
	locationsCmd.AddCommand(locationsListCmd)
	locationsCmd.AddCommand(locationsCreateCmd)
	locationsCmd.AddCommand(locationsGetCmd)
	locationsCmd.AddCommand(locationsDeleteCmd)

	locationsCreateCmd.Flags().String("name", "", "Location name")
	locationsCreateCmd.Flags().String("description", "", "Location description")
	locationsCreateCmd.Flags().Bool("freezer", false, "Mark as freezer location")
	_ = locationsCreateCmd.MarkFlagRequired("name")
}

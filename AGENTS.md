# Agents Overview

## What is grocy-cli?

A Go CLI tool for managing a self-hosted [Grocy](https://grocy.info) instance. It wraps the Grocy REST API to provide command-line access to products, stock, locations, barcodes, quantity units, and shopping locations.

## Architecture

The project has two packages:

- **`client/`** - HTTP client library for the Grocy API. Handles authentication (API key header), JSON serialisation, and error parsing. Provides both generic CRUD operations (via Grocy's `/objects/{entity}` pattern) and typed methods for stock and barcode endpoints.

- **`cmd/`** - Cobra command definitions. Each file maps to a top-level command group (locations, products, stock, barcodes, quantity-units, shopping-locations). The root command handles config loading from environment variables / `.env` file.

## Key patterns

- **Generic CRUD**: Grocy's `/objects/{entity}` endpoints share the same GET/POST/PUT/DELETE shape. `client/objects.go` provides generic helpers (`ListObjects`, `CreateObject`, `EditObject`, `DeleteObject`) that all entity commands reuse.

- **Config**: `GROCY_URL` and `GROCY_API_KEY` are loaded from env vars, with `.env` fallback via `godotenv`. This runs in the root command's `PersistentPreRunE` so it happens before any subcommand.

- **Output modes**: All list/get commands support `--json` for machine-readable output. Table output is the default.

- **Barcode integration**: The `barcodes lookup` command uses Grocy's built-in external barcode lookup (typically the OpenFoodFacts plugin). With `--add`, it auto-creates the product in Grocy.

## Working with the code

```bash
# Build
go build -o grocy-cli .

# Run (needs .env or env vars set)
./grocy-cli locations list

# Add a new command group
# 1. Add client methods in client/
# 2. Create cmd/<name>.go with cobra commands
# 3. Register in init() via rootCmd.AddCommand()
```

## Dependencies

- [cobra](https://github.com/spf13/cobra) - CLI framework
- [godotenv](https://github.com/joho/godotenv) - .env file loading

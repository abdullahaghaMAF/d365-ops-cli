package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/abdullahaghaMAF/d365-ops-cli/internal/output"
	"github.com/abdullahaghaMAF/d365-ops-cli/pkg/types"
	"github.com/spf13/cobra"
)

var schemaFull bool

var schemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Export CLI schema for tool registration",
	Run: func(cmd *cobra.Command, args []string) {
		format := GetOutputFormat()

		schema := buildSchema()

		if format == output.FormatRaw {
			data, _ := json.MarshalIndent(schema, "", "  ")
			fmt.Println(string(data))
			return
		}

		output.Render(types.NewSuccess("schema", "", schema, len(schema["commands"].([]map[string]interface{}))), format)
	},
}

func buildSchema() map[string]interface{} {
	commands := []map[string]interface{}{
		{
			"name":        "connect",
			"description": "Authenticate and connect to a D365 F&O environment",
			"args":        []string{"environment-url"},
			"flags": []map[string]string{
				{"name": "tenant-id", "type": "string", "description": "Azure AD tenant ID"},
				{"name": "client-id", "type": "string", "description": "Azure AD app client ID"},
				{"name": "client-secret", "type": "string", "description": "Azure AD app client secret"},
				{"name": "auth-method", "type": "string", "description": "Authentication method", "default": "client-credentials"},
				{"name": "profile", "type": "string", "description": "Profile name", "default": "default"},
			},
		},
		{
			"name":        "disconnect",
			"description": "Disconnect from the current environment",
		},
		{
			"name":        "status",
			"description": "Show current connection status",
		},
		{
			"name":        "company",
			"description": "Get or set the active legal entity",
			"args":        []string{"company-id (optional)"},
		},
		{
			"name":        "data find",
			"description": "Query records from a D365 entity",
			"args":        []string{"entity"},
			"flags": []map[string]string{
				{"name": "query", "type": "string", "description": "OData query string"},
			},
		},
		{
			"name":        "data find-type",
			"description": "Search for available D365 entity names",
			"args":        []string{"search"},
		},
		{
			"name":        "data metadata",
			"description": "Fetch entity metadata",
			"args":        []string{"entity"},
			"flags": []map[string]string{
				{"name": "keys", "type": "bool", "description": "Show only key fields"},
			},
		},
		{
			"name":        "data create",
			"description": "Create a new record",
			"args":        []string{"entity"},
			"flags": []map[string]string{
				{"name": "body", "type": "string", "description": "JSON body"},
			},
		},
		{
			"name":        "data update",
			"description": "Update an existing record",
			"args":        []string{"entity"},
			"flags": []map[string]string{
				{"name": "key", "type": "string", "description": "Record key"},
				{"name": "body", "type": "string", "description": "JSON body"},
			},
		},
		{
			"name":        "data delete",
			"description": "Delete a record",
			"args":        []string{"entity"},
			"flags": []map[string]string{
				{"name": "key", "type": "string", "description": "Record key"},
				{"name": "force", "type": "bool", "description": "Skip confirmation"},
			},
		},
		{
			"name":        "api find",
			"description": "Search for available D365 actions",
			"args":        []string{"search"},
		},
		{
			"name":        "api invoke",
			"description": "Invoke a D365 action or function",
			"args":        []string{"action-name"},
			"flags": []map[string]string{
				{"name": "entity", "type": "string", "description": "Entity for bound actions"},
				{"name": "body", "type": "string", "description": "JSON parameters"},
			},
		},
		{
			"name":        "batch",
			"description": "Execute multiple commands from JSONL",
			"flags": []map[string]string{
				{"name": "file", "type": "string", "description": "Path to JSONL batch file"},
			},
		},
		{
			"name":        "doctor",
			"description": "Check config, auth, and connectivity",
		},
		{
			"name":        "agent-prompt",
			"description": "Generate system prompt for AI agents",
		},
		{
			"name":        "schema",
			"description": "Export CLI schema for tool registration",
		},
		{
			"name":        "version",
			"description": "Print CLI version",
		},
	}

	schema := map[string]interface{}{
		"name":        "d365",
		"version":     Version,
		"description": "CLI for Dynamics 365 Finance & Operations",
		"commands":    commands,
		"global_flags": []map[string]string{
			{"name": "output", "short": "o", "type": "string", "description": "Output format: json, table, csv, raw"},
			{"name": "company", "short": "c", "type": "string", "description": "D365 company/legal entity"},
			{"name": "verbose", "short": "v", "type": "bool", "description": "Verbose output"},
		},
	}

	if schemaFull {
		schema["entities"] = getEntityCatalog()
		schema["guardrails"] = getGuardrailDescriptions()
	}

	return schema
}

func getEntityCatalog() []map[string]string {
	return []map[string]string{
		{"name": "CustomersV3", "description": "Customer master data"},
		{"name": "VendorsV2", "description": "Vendor master data"},
		{"name": "ReleasedProductsV2", "description": "Released products/items"},
		{"name": "SalesOrderHeadersV2", "description": "Sales order headers"},
		{"name": "SalesOrderLines", "description": "Sales order lines"},
		{"name": "PurchaseOrderHeadersV2", "description": "Purchase order headers"},
		{"name": "PurchaseOrderLines", "description": "Purchase order lines"},
		{"name": "GeneralJournalHeaders", "description": "GL journal headers"},
		{"name": "GeneralJournalLines", "description": "GL journal lines"},
		{"name": "MainAccounts", "description": "Chart of accounts"},
		{"name": "LegalEntities", "description": "Legal entities/companies"},
		{"name": "Warehouses", "description": "Warehouse master"},
		{"name": "InventItemLocations", "description": "Item inventory locations"},
		{"name": "ExchangeRates", "description": "Currency exchange rates"},
		{"name": "NumberSequences", "description": "Number sequences"},
		{"name": "SystemParameters", "description": "System parameters"},
		{"name": "BatchJobs", "description": "Batch job management"},
		{"name": "DataManagementProjects", "description": "DIXF data projects"},
		{"name": "WorkflowHeaders", "description": "Workflow definitions"},
	}
}

func getGuardrailDescriptions() []map[string]string {
	return []map[string]string{
		{"rule": "SELECT_WARNING", "description": "Warns when $select is missing to reduce payload size"},
		{"rule": "TOP_WARNING", "description": "Warns when $top is missing to prevent full-table scans"},
		{"rule": "HIGH_TOP_WARNING", "description": "Warns when $top exceeds 1000"},
		{"rule": "DELETE_CONFIRMATION", "description": "Requires confirmation before delete operations"},
		{"rule": "BULK_DELETE_BLOCK", "description": "Blocks wildcard or bulk delete attempts"},
		{"rule": "ENTITY_SUGGESTION", "description": "Suggests correct D365 entity names for common terms"},
	}
}

func init() {
	schemaCmd.Flags().BoolVar(&schemaFull, "full", false, "Include entity catalog and guardrail descriptions")
	rootCmd.AddCommand(schemaCmd)
}
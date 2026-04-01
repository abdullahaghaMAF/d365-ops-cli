package guardrails

import (
	"fmt"
	"strings"
)

// Warning represents a guardrail warning.
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CheckQuery validates an OData query and returns warnings.
func CheckQuery(entity string, query string) []Warning {
	warnings := make([]Warning, 0)

	// Warn if $select is missing
	if !strings.Contains(query, "$select") {
		warnings = append(warnings, Warning{
			Code:    "NO_SELECT",
			Message: fmt.Sprintf("No $select on %s — response may include all fields. Add $select to reduce payload.", entity),
		})
	}

	// Warn if $top is missing
	if !strings.Contains(query, "$top") {
		warnings = append(warnings, Warning{
			Code:    "NO_TOP",
			Message: fmt.Sprintf("No $top on %s — may return all records. Add $top to limit results.", entity),
		})
	}

	// Warn if $top value is very high
	if strings.Contains(query, "$top=") {
		topIdx := strings.Index(query, "$top=")
		topVal := query[topIdx+5:]
		if ampIdx := strings.Index(topVal, "&"); ampIdx != -1 {
			topVal = topVal[:ampIdx]
		}
		var topNum int
		if _, err := fmt.Sscanf(topVal, "%d", &topNum); err == nil && topNum > 1000 {
			warnings = append(warnings, Warning{
				Code:    "HIGH_TOP",
				Message: fmt.Sprintf("$top=%d is very high — consider paging to avoid timeouts.", topNum),
			})
		}
	}

	return warnings
}

// ValidateDelete checks if a delete operation should proceed.
func ValidateDelete(entity string, key string) error {
	if key == "" {
		return fmt.Errorf("delete requires a key — refusing to delete without a specific record identifier")
	}

	// Block wildcard or empty key deletes
	if key == "*" || key == "all" {
		return fmt.Errorf("bulk delete is not allowed — delete one record at a time")
	}

	return nil
}

// ValidateEntity checks for common entity name mistakes.
func ValidateEntity(entity string) []Warning {
	warnings := make([]Warning, 0)

	// Common D365 entity mappings for suggestions
	suggestions := map[string]string{
		"customer":       "CustomersV3",
		"customers":      "CustomersV3",
		"vendor":         "VendorsV2",
		"vendors":        "VendorsV2",
		"item":           "ReleasedProductsV2",
		"items":          "ReleasedProductsV2",
		"product":        "ReleasedProductsV2",
		"products":       "ReleasedProductsV2",
		"salesorder":     "SalesOrderHeadersV2",
		"salesorders":    "SalesOrderHeadersV2",
		"purchaseorder":  "PurchaseOrderHeadersV2",
		"purchaseorders": "PurchaseOrderHeadersV2",
		"legalentity":    "LegalEntities",
		"legalentities":  "LegalEntities",
		"journal":        "GeneralJournalHeaders",
		"journals":       "GeneralJournalHeaders",
		"glaccount":      "MainAccounts",
		"glaccounts":     "MainAccounts",
		"warehouse":      "Warehouses",
		"warehouses":     "Warehouses",
	}

	lower := strings.ToLower(entity)
	if suggestion, ok := suggestions[lower]; ok && entity != suggestion {
		warnings = append(warnings, Warning{
			Code:    "ENTITY_SUGGESTION",
			Message: fmt.Sprintf("Did you mean '%s'? Common D365 entity name for '%s'.", suggestion, entity),
		})
	}

	return warnings
}
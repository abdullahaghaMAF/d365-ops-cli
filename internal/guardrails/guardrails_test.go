package guardrails

import (
	"testing"
)

func TestCheckQueryNoSelect(t *testing.T) {
	warnings := CheckQuery("Customers", "$top=5")
	found := false
	for _, w := range warnings {
		if w.Code == "NO_SELECT" {
			found = true
		}
	}
	if !found {
		t.Error("expected NO_SELECT warning")
	}
}

func TestCheckQueryNoTop(t *testing.T) {
	warnings := CheckQuery("Customers", "$select=Name")
	found := false
	for _, w := range warnings {
		if w.Code == "NO_TOP" {
			found = true
		}
	}
	if !found {
		t.Error("expected NO_TOP warning")
	}
}

func TestCheckQueryHighTop(t *testing.T) {
	warnings := CheckQuery("Customers", "$top=5000&$select=Name")
	found := false
	for _, w := range warnings {
		if w.Code == "HIGH_TOP" {
			found = true
		}
	}
	if !found {
		t.Error("expected HIGH_TOP warning")
	}
}

func TestCheckQueryClean(t *testing.T) {
	warnings := CheckQuery("Customers", "$top=5&$select=Name")
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %d", len(warnings))
	}
}

func TestValidateDeleteEmpty(t *testing.T) {
	err := ValidateDelete("Customers", "")
	if err == nil {
		t.Error("expected error for empty key")
	}
}

func TestValidateDeleteWildcard(t *testing.T) {
	err := ValidateDelete("Customers", "*")
	if err == nil {
		t.Error("expected error for wildcard key")
	}
}

func TestValidateDeleteValid(t *testing.T) {
	err := ValidateDelete("Customers", "'CUST001'")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestValidateEntitySuggestion(t *testing.T) {
	warnings := ValidateEntity("customers")
	found := false
	for _, w := range warnings {
		if w.Code == "ENTITY_SUGGESTION" {
			found = true
		}
	}
	if !found {
		t.Error("expected ENTITY_SUGGESTION warning for 'customers'")
	}
}

func TestValidateEntityCorrect(t *testing.T) {
	warnings := ValidateEntity("CustomersV3")
	for _, w := range warnings {
		if w.Code == "ENTITY_SUGGESTION" {
			t.Error("did not expect suggestion for correct entity name")
		}
	}
}
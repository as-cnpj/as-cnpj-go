package ascnpj

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type vectorCase struct {
	ID         string `json:"id"`
	Value      string `json:"value"`
	Normalized string `json:"normalized"`
	Formatted  string `json:"formatted"`
	Reason     string `json:"reason"`
}

type vectorDocument struct {
	Valid   []vectorCase `json:"valid"`
	Invalid []vectorCase `json:"invalid"`
}

func TestNormalize(t *testing.T) {
	value, err := Normalize("12.abc.345/01de-35")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value != "12ABC34501DE35" {
		t.Fatalf("unexpected normalized value: %s", value)
	}
}

func TestCalculateCheckDigits(t *testing.T) {
	value, err := CalculateCNPJCheckDigits("12ABC34501DE")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if value != "35" {
		t.Fatalf("unexpected check digits: %s", value)
	}
}

func TestStrictMode(t *testing.T) {
	if !IsValid("12.ABC.345/01DE-35", Strict()) {
		t.Fatalf("strict should accept masked canonical input")
	}

	if !IsValid("12ABC34501DE35", Strict()) {
		t.Fatalf("strict should accept uppercase unmasked canonical input")
	}

	if IsValid("12ABC34501DE35 ", Strict()) {
		t.Fatalf("strict should reject non canonical input")
	}
}

func TestASCIIGuard(t *testing.T) {
	if IsValid("12.ABC.345/01DÉ-35") {
		t.Fatalf("unicode input should be invalid")
	}

	if _, err := Normalize("12.ABC.345/01DÉ-35"); err == nil {
		t.Fatalf("normalize should reject unicode")
	}
}

func TestBatchValidation(t *testing.T) {
	result, err := ValidateMany([]any{
		"12.ABC.345/01DE-35",
		"12.ABC.345/01DE-36",
		nil,
	})
	if err != nil {
		t.Fatalf("unexpected batch error: %v", err)
	}

	if result.Summary.Total != 3 || result.Summary.Valid != 1 || result.Summary.Invalid != 2 {
		t.Fatalf("unexpected summary: %+v", result.Summary)
	}

	if result.Summary.Reasons[ReasonInvalidCheckDigit] != 1 {
		t.Fatalf("unexpected invalid check digit count")
	}

	if result.Summary.Reasons[ReasonInvalidType] != 1 {
		t.Fatalf("unexpected invalid type count")
	}
}

func TestBatchRejectsNil(t *testing.T) {
	if _, err := ValidateMany(nil); err == nil {
		t.Fatalf("batch should reject nil slice")
	}
}

func TestVectors(t *testing.T) {
	document := readVectors(t)

	for _, current := range document.Valid {
		if !IsValid(current.Value) {
			t.Fatalf("valid vector rejected: %s", current.ID)
		}

		normalized, err := Normalize(current.Value)
		if err != nil {
			t.Fatalf("normalize failed for %s: %v", current.ID, err)
		}

		if normalized != current.Normalized {
			t.Fatalf("unexpected normalized value for %s: %s", current.ID, normalized)
		}

		formatted := Format(current.Value)
		if formatted == nil || *formatted != current.Formatted {
			t.Fatalf("unexpected formatted value for %s", current.ID)
		}
	}

	for _, current := range document.Invalid {
		if IsValid(current.Value) {
			t.Fatalf("invalid vector accepted: %s", current.ID)
		}
	}
}

func readVectors(t *testing.T) vectorDocument {
	t.Helper()

	path := filepath.Join("vectors", "cnpj.json")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read vectors: %v", err)
	}

	var document vectorDocument
	if err := json.Unmarshal(content, &document); err != nil {
		t.Fatalf("failed to parse vectors: %v", err)
	}

	return document
}


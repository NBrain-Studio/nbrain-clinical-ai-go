package clinical

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func luhnCheck(digits string) bool {
	sum := 0
	dbl := false
	for i := len(digits) - 1; i >= 0; i-- {
		c := digits[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if dbl {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		dbl = !dbl
	}
	return sum%10 == 0
}

// ValidateSaudiNationalID validates a 10-digit Saudi Citizen (1...) or Iqama (2...) ID with Luhn check.
func ValidateSaudiNationalID(id string) error {
	clean := strings.TrimSpace(id)
	if len(clean) != 10 || (clean[0] != '1' && clean[0] != '2') {
		return fmt.Errorf("invalid Saudi ID/Iqama %q: must be 10 digits starting with 1 or 2", id)
	}
	if !luhnCheck(clean) {
		return fmt.Errorf("invalid Saudi ID/Iqama %q: failed Luhn check digit", id)
	}
	return nil
}

// ValidateEmiratesID validates a UAE Emirates ID (784-YYYY-NNNNNNN-C) used by NABIDH, Malaffi, and Riayati.
func ValidateEmiratesID(id string) error {
	clean := strings.ReplaceAll(strings.TrimSpace(id), "-", "")
	if len(clean) != 15 || !strings.HasPrefix(clean, "784") {
		return fmt.Errorf("invalid UAE Emirates ID %q: must be 15 digits starting with 784", id)
	}
	if !luhnCheck(clean) {
		return fmt.Errorf("invalid UAE Emirates ID %q: failed check digit", id)
	}
	return nil
}

// ValidateNPHIESFHIRBundle validates structural compliance of a Saudi CHI NPHIES HL7 FHIR R4 message bundle.
func ValidateNPHIESFHIRBundle(rawJSON []byte) error {
	var bundle struct {
		ResourceType string `json:"resourceType"`
		Type         string `json:"type"`
		Entry        []struct {
			Resource struct {
				ResourceType string `json:"resourceType"`
			} `json:"resource"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(rawJSON, &bundle); err != nil {
		return fmt.Errorf("invalid FHIR JSON: %w", err)
	}
	if bundle.ResourceType != "Bundle" {
		return fmt.Errorf("expected resourceType Bundle, got %q", bundle.ResourceType)
	}
	if bundle.Type != "message" {
		return fmt.Errorf("NPHIES requires Bundle.type=message, got %q", bundle.Type)
	}
	hasHeader := false
	hasDomain := false
	for _, e := range bundle.Entry {
		switch e.Resource.ResourceType {
		case "MessageHeader":
			hasHeader = true
		case "Claim", "CoverageEligibilityRequest", "Patient":
			hasDomain = true
		}
	}
	if !hasHeader || !hasDomain {
		return errors.New("NPHIES Bundle must include both a MessageHeader and a domain resource (Claim/Patient/CoverageEligibilityRequest)")
	}
	return nil
}

package convert

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tahayassine/facturx-go/pkg/cii"
	"github.com/tahayassine/facturx-go/pkg/en16931"
	"github.com/tahayassine/facturx-go/pkg/facturx"
	"github.com/tahayassine/facturx-go/pkg/ubl"
)

// jsonDecode is a thin wrapper kept here so all decoders live next to Decode().
func jsonDecode(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// Format represents a supported invoice format.
type Format string

const (
	FormatCII      Format = "cii"
	FormatUBL      Format = "ubl"
	FormatFacturX  Format = "facturx"
	FormatJSON     Format = "json"
)

// ParseFormat normalizes a format string.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "cii", "xml-cii", "cross-industry-invoice":
		return FormatCII, nil
	case "ubl", "xml-ubl", "universal-business-language":
		return FormatUBL, nil
	case "facturx", "factur-x", "zugferd":
		return FormatFacturX, nil
	case "json":
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("unknown format: %s (supported: cii, ubl, facturx, json)", s)
	}
}

// Decode parses invoice data in the given format into an EN 16931 Invoice.
func Decode(data []byte, format Format) (*en16931.Invoice, error) {
	switch format {
	case FormatCII:
		return cii.Decode(data)
	case FormatUBL:
		return ubl.Decode(data)
	case FormatFacturX:
		return facturx.Parse(data)
	case FormatJSON:
		var inv en16931.Invoice
		if err := jsonDecode(data, &inv); err != nil {
			return nil, fmt.Errorf("decode json: %w", err)
		}
		return &inv, nil
	default:
		return nil, fmt.Errorf("unsupported input format: %s", format)
	}
}

// Encode serializes an EN 16931 Invoice to the given format.
func Encode(inv *en16931.Invoice, format Format) ([]byte, error) {
	switch format {
	case FormatCII:
		return cii.Encode(inv)
	case FormatUBL:
		return ubl.Encode(inv)
	case FormatFacturX:
		return facturx.Generate(inv, facturx.GenerateOptions{
			Profile: facturx.ProfileEN16931,
		})
	default:
		return nil, fmt.Errorf("unsupported output format: %s", format)
	}
}

// Convert transforms invoice data from one format to another.
func Convert(data []byte, from, to Format) ([]byte, error) {
	inv, err := Decode(data, from)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", from, err)
	}

	result := en16931.Validate(inv)
	if !result.Valid {
		return nil, fmt.Errorf("validation failed with %d errors: %s", len(result.Errors), result.Errors[0].Error())
	}

	return Encode(inv, to)
}

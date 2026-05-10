package facturx_test

import (
	"testing"

	"github.com/tahayassine/facturx-go/pkg/facturx"
)

func BenchmarkGenerate(b *testing.B) {
	inv := exampleInvoice()
	opts := facturx.GenerateOptions{
		Profile:  facturx.ProfileEN16931,
		Language: "fr",
	}
	b.ResetTimer()
	for b.Loop() {
		facturx.Generate(inv, opts)
	}
}

func BenchmarkParse(b *testing.B) {
	inv := exampleInvoice()
	pdf, _ := facturx.Generate(inv, facturx.GenerateOptions{
		Profile: facturx.ProfileEN16931,
	})
	b.ResetTimer()
	for b.Loop() {
		facturx.Parse(pdf)
	}
}

package ubl_test

import (
	"testing"

	"github.com/tahayassine/facturx-go/pkg/ubl"
)

func BenchmarkEncode(b *testing.B) {
	inv := sampleInvoice()
	b.ResetTimer()
	for b.Loop() {
		ubl.Encode(inv)
	}
}

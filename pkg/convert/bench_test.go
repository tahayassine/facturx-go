package convert_test

import (
	"testing"

	"github.com/tahayassine/facturx-go/pkg/cii"
	"github.com/tahayassine/facturx-go/pkg/convert"
)

func BenchmarkDetect(b *testing.B) {
	inv := sampleInvoice()
	data, _ := cii.Encode(inv)
	b.ResetTimer()
	for b.Loop() {
		convert.Detect(data)
	}
}

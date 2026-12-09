package templates_test

import (
	"testing"

	"github.com/Al-Barbari/silo/internal/templates"
)

func BenchmarkLoadBuiltin(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := templates.LoadBuiltin("claude-code"); err != nil {
			b.Fatal(err)
		}
	}
}

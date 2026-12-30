package lexer_test

import (
	"fmt"
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
)

func TestPositionString(t *testing.T) {
	for _, p := range []lexer.Position{
		{},
		{Line: 3, Column: 42},
		{Filename: "src/α:β.txt", Line: 123, Column: 9},
		{Filename: "file", Line: -1, Column: -2},
	} {
		want := fmt.Sprintf("%d:%d", p.Line, p.Column)
		if p.Filename != "" {
			want = p.Filename + ":" + want
		}
		if got := p.String(); got != want {
			t.Errorf("%#v.String() = %q, want %q", p, got, want)
		}
	}
}

func BenchmarkPositionString(b *testing.B) {
	for _, name := range []string{"", "src/config/example.toml"} {
		b.Run(name, func(b *testing.B) {
			p := lexer.Position{Filename: name, Line: 1250, Column: 12}
			for b.Loop() {
				_ = p.String()
			}
		})
	}
}

package ftfy

import (
	"io"
	"strings"
	"testing"
)

var benchInputs = map[string]string{
	"ascii":    "The quick brown fox jumps over the lazy dog.",
	"clean":    "Voix ambiguë d'un cœur qui au zéphyr préfère les jattes de kiwis.",
	"mojibake": "âœ” No problems, donâ€™t worry about cafÃ© or sÃ³",
	"html":     "&lt;3 &amp; &eacute;lan",
}

func BenchmarkFixText(b *testing.B) {
	for name, in := range benchInputs {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(in)))
			for i := 0; i < b.N; i++ {
				FixText(in)
			}
		})
	}
}

func BenchmarkFixReaderLargeFile(b *testing.B) {
	var sb strings.Builder
	for sb.Len() < 4<<20 {
		sb.WriteString("cafÃ© crème brûlée, plain ascii, â€œquotedâ€\u009d text\n")
	}
	data := sb.String()
	cfg := DefaultConfig()

	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := FixReader(strings.NewReader(data), io.Discard, cfg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBadness(b *testing.B) {
	in := benchInputs["mojibake"]
	for i := 0; i < b.N; i++ {
		Badness(in)
	}
}

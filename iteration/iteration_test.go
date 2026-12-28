package iteration

import "testing"

const count = 4

func TestIterate(t *testing.T) {
	repeated := Repeat("a")
	expected := "aaaa"

	if repeated != expected {
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func Repeat(char string) string {
	final := ""
	for i := 0; i < count; i++ {
		final += char
	}
	return final
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a")
	}
}

package helloworld

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Nana", "ind")
	want := "Hello, Nana"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestHello1(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T) {
		got := Hello("Chris", "ind")
		want := "Hello, Chris"

		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})
	t.Run("say 'Hello, World' when an empty string is supplied", func(t *testing.T) {
		got := Hello("", "Spanish")
		want := "Hola, World"

		if got != want {
			t.Errorf("got %q want %q", got, want)
		}
	})
}

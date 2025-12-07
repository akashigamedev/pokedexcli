package repl

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "    hello world    ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander BulBasaur Pikachu    ",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Fatalf("length mismatch. expected %d, got %d", len(c.expected), len(actual))
		}

		for i := range actual {
			got := actual[i]
			want := c.expected[i]
			if got != want {
				t.Fatalf("expected: %v, got: %v", got, want)
			}
		}
	}
}

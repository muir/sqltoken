package sqltoken

import "testing"

func TestTokenizeClassifiesControlCharactersAsOther(t *testing.T) {
	for _, control := range []byte{0x00, 0x01, 0x08, 0x1f, 0x7f} {
		got := Tokenize(string([]byte{'x', control, 'y'}), Config{})

		if len(got) != 3 {
			t.Fatalf("control character 0x%02x produced %d tokens, want 3: %#v", control, len(got), got)
		}
		if got[1].Type != Other || got[1].Text != string([]byte{control}) {
			t.Fatalf("control character 0x%02x produced %#v, want an Other token", control, got[1])
		}
	}
}

func TestTokenizeKeepsWhitespaceCharactersAsWhitespace(t *testing.T) {
	for _, whitespace := range []byte{' ', '\t', '\n', '\r', '\v', '\f'} {
		got := Tokenize(string([]byte{'x', whitespace, 'y'}), Config{})

		if len(got) != 3 {
			t.Fatalf("whitespace character 0x%02x produced %d tokens, want 3: %#v", whitespace, len(got), got)
		}
		if got[1].Type != Whitespace || got[1].Text != string([]byte{whitespace}) {
			t.Fatalf("whitespace character 0x%02x produced %#v, want a Whitespace token", whitespace, got[1])
		}
	}
}

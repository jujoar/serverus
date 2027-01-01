package window

import (
	"errors"
	"testing"
)

// The writer is a fake: a test must not replace the user's clipboard.
func TestCopyRequest(t *testing.T) {
	var got []string
	write := func(text string) error {
		got = append(got, text)
		if text == "locked" {
			return errors.New("another program holds the clipboard")
		}
		return nil
	}
	for _, test := range []struct {
		message, reply string
		ok             bool
	}{
		{"copy:https://example.com/a?b=1#c:d", msgCopied, true},
		{"copy:locked", msgCopyFailed, true},
		{"fullscreen:toggle", "", false},
		{"", "", false},
	} {
		reply, ok := copyRequest(test.message, write)
		if reply != test.reply || ok != test.ok {
			t.Errorf("copyRequest(%q) = %q, %v; want %q, %v", test.message, reply, ok, test.reply, test.ok)
		}
	}
	if len(got) != 2 || got[0] != "https://example.com/a?b=1#c:d" {
		t.Errorf("wrote %q", got)
	}
}

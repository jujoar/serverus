package window

import "strings"

// The page asks the window to copy: a browser refuses the clipboard to a gamepad
// press, or never answers it. As web/src/webview.ts spells them.
const (
	msgCopy       = "copy:" // followed by the text
	msgCopied     = "copy:done"
	msgCopyFailed = "copy:failed"
)

// copyRequest serves message with write if it asks to copy, and returns the
// answer for the page.
func copyRequest(message string, write func(string) error) (reply string, ok bool) {
	text, ok := strings.CutPrefix(message, msgCopy)
	if !ok {
		return "", false
	}
	if err := write(text); err != nil {
		return msgCopyFailed, true
	}
	return msgCopied, true
}

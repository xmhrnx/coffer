package apple

import (
	"errors"
	"strings"
	"testing"
)

func TestRejectMalformedProfile(t *testing.T) {
	t.Parallel()
	for name, contents := range map[string]string{
		"blank UUID":       "<key>UUID</key><string> </string>",
		"wrong UUID type":  "<key>UUID</key><true/>",
		"missing dict end": "<key>UUID</key><string>test</string></array>",
		"multiple roots":   "<key>UUID</key><string>test</string></dict><dict>",
		"extreme nesting":  "<key>UUID</key><string>test</string><key>Other</key>" + strings.Repeat("<array>", 150) + strings.Repeat("</array>", 150),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			xml := `<?xml version="1.0"?><plist><dict>` + contents + "</dict></plist>"
			if _, err := ParseProfile([]byte(xml)); !errors.Is(err, ErrNotProfile) {
				t.Errorf("got %v, want ErrNotProfile", err)
			}
		})
	}
}

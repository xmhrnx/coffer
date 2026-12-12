package format

import "testing"

func TestCount(t *testing.T) {
	for _, tc := range []struct {
		n          int
		word, want string
	}{
		{0, "app", "0 apps"}, {1, "repository", "1 repository"}, {2, "repository", "2 repositories"},
	} {
		if got := Count(tc.n, tc.word); got != tc.want {
			t.Errorf("Count(%d, %q) = %q, want %q", tc.n, tc.word, got, tc.want)
		}
	}
}

func TestSentence(t *testing.T) {
	if got := Sentence("échec"); got != "Échec" {
		t.Errorf("Sentence split the first character: %q", got)
	}
}

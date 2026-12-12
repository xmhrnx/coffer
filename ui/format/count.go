package format

import (
	"fmt"
)

func Count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}

	if word == "repository" {
		return fmt.Sprintf("%d repositories", n)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

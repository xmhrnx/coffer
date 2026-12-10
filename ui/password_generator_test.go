package ui

import (
	"coffer/internal/vault"
	"strings"
	"testing"

	"github.com/xmhrnx/giode/v2"
)

func TestPasswordGeneratorFillsSecretValue(t *testing.T) {
	field := giode.Input.Text("Secret value").Password(true)
	var generator passwordGenerator
	generator.init(field)
	generator.reset(vault.DefaultPasswordOptions())

	if generator.view() == nil {
		t.Fatal("GOX view did not return an element")
	}
	generator.generate()
	if len(field.Text()) != vault.DefaultPasswordLength {
		t.Fatal("default generation did not fill the secret value")
	}

	generator.length.SetValue(15)
	generator.lowercase.SetChecked(false)
	generator.uppercase.SetChecked(false)
	generator.symbols.SetChecked(false)
	generator.generate()
	got := field.Text()
	if len(got) != 15 || strings.Trim(got, "0123456789") != "" {
		t.Fatal("generated value does not match the selected length and character type")
	}

	generator.digits.SetChecked(false)
	generator.generate()
	if generator.err == "" || field.Text() != got {
		t.Fatal("invalid options should show an error and preserve the previous value")
	}
}

package ui

import (
	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

type passwordGenerator struct {
	length                                *giode.NumberInputElement
	lowercase, uppercase, digits, symbols *giode.CheckboxElement
	button                                *pillButton
	value                                 *giode.InputElement
	err                                   string
}

func (g *passwordGenerator) init(value *giode.InputElement) {
	g.value = value
	g.length = giode.Input.Number(vault.DefaultPasswordLength, fieldStyles).
		Range(1, vault.MaxPasswordLength).Decimals(0).Label("Password length")
	g.lowercase = giode.Input.Checkbox("Lowercase")
	g.uppercase = giode.Input.Checkbox("Uppercase")
	g.digits = giode.Input.Checkbox("Digits")
	g.symbols = giode.Input.Checkbox("Symbols")
	g.button = newPillButton("Generate", "sparkles", toneQuiet).handle(g.generate)
}

func (g *passwordGenerator) reset() {
	g.length.SetValue(vault.DefaultPasswordLength)
	g.lowercase.SetChecked(true)
	g.uppercase.SetChecked(true)
	g.digits.SetChecked(true)
	g.symbols.SetChecked(true)
	g.err = ""
}

func (g *passwordGenerator) generate() {
	password, err := vault.GeneratePassword(vault.PasswordOptions{
		Length:    int(g.length.Value()),
		Lowercase: g.lowercase.Checked(),
		Uppercase: g.uppercase.Checked(),
		Digits:    g.digits.Checked(),
		Symbols:   g.symbols.Checked(),
	})
	if err != nil {
		g.err = err.Error()
		return
	}
	g.err = ""
	g.value.SetText(password)
}

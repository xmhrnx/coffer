package ui

import (
	"coffer/internal/vault"
	"coffer/ui/controls"
	"coffer/ui/theme"

	"github.com/xmhrnx/giode/v2"
)

type passwordGenerator struct {
	length                                *giode.NumberInputElement
	lowercase, uppercase, digits, symbols *giode.CheckboxElement
	button                                *controls.Pill
	value                                 *giode.InputElement
	err                                   string
}

func (g *passwordGenerator) init(value *giode.InputElement) {
	g.value = value
	g.length = giode.Input.Number(vault.DefaultPasswordLength, theme.Field).
		Range(1, vault.MaxPasswordLength).Decimals(0).Label("Password length")
	g.lowercase = giode.Input.Checkbox("Lowercase")
	g.uppercase = giode.Input.Checkbox("Uppercase")
	g.digits = giode.Input.Checkbox("Digits")
	g.symbols = giode.Input.Checkbox("Symbols")
	g.button = controls.NewPill("Generate", "sparkles", controls.Quiet).Handle(g.generate)
}

func (g *passwordGenerator) reset(o vault.PasswordOptions) {
	g.length.SetValue(float64(o.Length))
	g.lowercase.SetChecked(o.Lowercase)
	g.uppercase.SetChecked(o.Uppercase)
	g.digits.SetChecked(o.Digits)
	g.symbols.SetChecked(o.Symbols)
	g.err = ""
}

func (g *passwordGenerator) options() vault.PasswordOptions {
	return vault.PasswordOptions{
		Length:    int(g.length.Value()),
		Lowercase: g.lowercase.Checked(),
		Uppercase: g.uppercase.Checked(),
		Digits:    g.digits.Checked(),
		Symbols:   g.symbols.Checked(),
	}
}

func (g *passwordGenerator) generate() {
	password, err := vault.GeneratePassword(g.options())
	if err != nil {
		g.err = err.Error()
		return
	}
	g.err = ""
	g.value.SetText(password)
}

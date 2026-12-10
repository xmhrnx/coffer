package ui

import (
	"regexp"
	"testing"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func TestPasswordSettingsAreUsedByManualAndStandardGenerators(t *testing.T) {
	d := &vault.Data{}
	r := &Root{all: d, store: &profileTestVault{}}
	settings := newPasswordSettingsDialog(r)
	settings.open()
	settings.generator.length.SetValue(19)
	settings.generator.lowercase.SetChecked(false)
	settings.generator.uppercase.SetChecked(false)
	settings.commit()

	expected := regexp.MustCompile(`^[0-9]{19}$`)
	field := giode.Input.Text("Value").Password(true)
	var manual passwordGenerator
	manual.init(field)
	manual.reset(d.PasswordOptions())
	manual.generate()
	if !expected.MatchString(field.Text()) {
		t.Fatal("manual generator did not use Settings")
	}
	sp := &vault.Space{}
	a := &vault.App{ID: "app"}
	sp.AddStandardSecretsWithOptions(a, d.PasswordOptions())
	values, _ := sp.ResolveAll(a)
	if !expected.MatchString(values["KEYCHAIN_PASSWORD"]) {
		t.Fatal("standard CI set did not use Settings")
	}
}

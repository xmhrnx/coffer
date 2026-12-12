package ui

import (
	"errors"
	"regexp"
	"testing"

	"coffer/internal/vault"

	"github.com/xmhrnx/giode/v2"
)

func TestPasswordSettingsAreUsedByManualAndStandardGenerators(t *testing.T) {
	d := &vault.Data{}
	r := &Root{all: d, data: &vault.Space{}, store: &profileTestVault{}, toasts: giode.Toaster()}
	settings := newSettingsDialog(r)
	settings.open("")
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

type settingsTestVault struct {
	profileTestVault
	saves int
	err   error
}

func (s *settingsTestVault) Save(*vault.Data) error {
	s.saves++
	return s.err
}

func TestSettingsSaveAccountsAndDefaultsTogether(t *testing.T) {
	store := &settingsTestVault{}
	old := vault.Accounts{GitHubToken: "original"}
	space := &vault.Space{Accounts: old}
	data := &vault.Data{Spaces: []*vault.Space{space}}
	r := &Root{all: data, data: space, store: store, toasts: giode.Toaster()}
	d := newSettingsDialog(r)
	d.open("")
	d.githubToken.SetText(" new ")
	d.gitlabURL.SetText("http://example.com")
	d.generator.length.SetValue(24)
	d.commit()
	if !d.Opened() || d.gitlabState == "" || space.Accounts != old || data.PasswordDefaults != nil || store.saves != 0 {
		t.Fatal("invalid URL should leave both sections unsaved")
	}
	d.gitlabURL.SetText("https://example.com/")
	d.generator.length.SetValue(1)
	d.commit()
	if !d.Opened() || d.generator.err == "" || space.Accounts != old || data.PasswordDefaults != nil || store.saves != 0 {
		t.Fatal("invalid password options should leave both sections unsaved")
	}
	d.generator.length.SetValue(24)
	store.err = errors.New("save failed")
	d.commit()
	if !d.Opened() || space.Accounts != old || data.PasswordDefaults != nil || store.saves != 1 {
		t.Fatal("failed save should restore both sections and keep edits open")
	}
	store.err = nil
	d.commit()
	if d.Opened() || space.Accounts.GitHubToken != "new" || space.Accounts.GitLabURL != "https://example.com" || data.PasswordOptions().Length != 24 || store.saves != 2 {
		t.Fatal("retry should save both sections in a single write")
	}
	d.open("")
	d.resetDefaults()
	d.githubToken.SetText("discard")
	d.close()
	d.open("")
	if d.generator.options().Length != 24 || d.githubToken.Text() != "new" || store.saves != 2 {
		t.Fatal("cancel should discard unsaved changes in both sections")
	}
}

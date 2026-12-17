//go:build demo

package platform

import (
	"coffer/internal/vault"
	"time"
)

// OpenVault returns an in-memory vault filled with sample apps, so demo
// builds never read or write a real one.
func OpenVault() (Vault, error) { return &demoVault{}, nil }

type demoVault struct{ data *vault.Data }

func (d *demoVault) Load() (*vault.Data, error) {
	if d.data == nil {
		now := time.Now()
		personal := sampleData(now)
		personal.Normalize()
		addSampleGlobals(personal, now)
		client := sampleClient(now)
		d.data = &vault.Data{OrchardDisabled: true, UpdateChecksDisabled: true, Spaces: []*vault.Space{personal, client}, Current: personal.ID}
		d.data.Normalize()
	}

	return d.data, nil
}

func (d *demoVault) Save(data *vault.Data) error {
	d.data = data
	return nil
}

func (d *demoVault) Lock() {}

func sampleData(now time.Time) *vault.Space {
	day := 24 * time.Hour
	blob := []byte("sample file contents")
	item := func(kind vault.Kind, name, file, detail string, expires time.Duration, password string) *vault.Item {
		it := &vault.Item{
			ID: vault.NewID(), Kind: kind, Name: name, FileName: file, Data: blob,
			Detail: detail, Password: password, Added: now.Add(-expires / 10),
		}
		if expires != 0 {
			it.Expires = now.Add(expires)
		}

		return it
	}

	return &vault.Space{
		ID: vault.NewID(), Name: "Driftwood Labs", Color: 0, Created: now,
		Accounts: vault.Accounts{GitHubToken: "demo"}, Apps: []*vault.App{
			{
				ID: vault.NewID(), Name: "Driftwood", BundleID: "com.driftwood.ios", TeamID: "7QX2K9LM4P", Color: 0, Created: now,
				GitHubRepo: "driftwood-labs/driftwood-ios",
				Items: []*vault.Item{
					item(vault.KindProfile, "Driftwood App Store", "Driftwood_AppStore.mobileprovision", "App Store · com.driftwood.ios", 287*day, ""),
					item(vault.KindProfile, "Driftwood Development", "Driftwood_Dev.mobileprovision", "Development · com.driftwood.ios · 6 devices", 23*day, ""),
					item(vault.KindProfile, "Driftwood Ad Hoc", "Driftwood_AdHoc.mobileprovision", "Ad Hoc · com.driftwood.ios · 14 devices", -4*day, ""),
					item(vault.KindP12, "Apple Distribution: Driftwood Labs (7QX2K9LM4P)", "distribution.p12", "Apple Distribution · 7QX2K9LM4P · Serial 5A1F0C9E33B2…", 311*day, "pine-harbor-4417"),
					item(vault.KindP12, "Apple Development: Sam Rivera (H8D3J2Q1WZ)", "development.p12", "Apple Development · 7QX2K9LM4P · Serial 19BC77E0A4D1…", 142*day, "lantern-quiet-88"),
					{ID: vault.NewID(), Kind: vault.KindSecret, Name: "Notarization app-specific password", Password: "abcd-efgh-ijkl-mnop", Added: now.Add(-60 * day)},
				},
			},
			{
				ID: vault.NewID(), Name: "Ledgerline", BundleID: "io.ledgerline.mac", TeamID: "7QX2K9LM4P", Color: 3, Created: now,
				Items: []*vault.Item{
					item(vault.KindProfile, "Ledgerline Developer ID", "Ledgerline.provisionprofile", "Developer ID · io.ledgerline.mac", 1650*day, ""),
					item(vault.KindP12, "Developer ID Application: Driftwood Labs (7QX2K9LM4P)", "devid.p12", "Developer ID Application · 7QX2K9LM4P", 1650*day, "granite-sky-2291"),
				},
			},
			{
				ID: vault.NewID(), Name: "Pocket Tides", BundleID: "com.pockettides.app", TeamID: "N4V8C2R7TS", Color: 5, Created: now,
				Items: []*vault.Item{
					item(vault.KindProfile, "Pocket Tides App Store", "PocketTides.mobileprovision", "App Store · com.pockettides.app", 12*day, ""),
				},
			},
			{ID: vault.NewID(), Name: "Sundial Widgets", BundleID: "co.sundial.widgets", TeamID: "N4V8C2R7TS", Color: 6, Created: now},
		},
	}
}

func addSampleGlobals(d *vault.Space, now time.Time) {
	g := d.Globals
	g.Items = []*vault.Item{
		{
			ID: vault.NewID(), Kind: vault.KindAPIKey, Name: "Team App Store Connect key", FileName: "AuthKey_4R7T2XK9QB.p8",
			Data: []byte("sample key"), KeyID: "4R7T2XK9QB", IssuerID: "69a6de7f-03e1-47e3-e053-5b8c7c11a4d1", Added: now,
		},
		{
			ID: vault.NewID(), Kind: vault.KindP12, Name: "Apple Distribution: Driftwood Labs (7QX2K9LM4P)", FileName: "team-distribution.p12",
			Data: []byte("sample p12"), Password: "harbor-slate-5120", Detail: "Apple Distribution · 7QX2K9LM4P",
			Expires: now.Add(300 * 24 * time.Hour), Added: now,
		},
		{
			ID: vault.NewID(), Kind: vault.KindCertificate, Name: "Apple Distribution: Driftwood Labs (7QX2K9LM4P)", FileName: "distribution.cer",
			Data: []byte("sample cer"), Detail: "Apple Distribution · 7QX2K9LM4P · Serial 77C0A1D2…",
			Expires: now.Add(300 * 24 * time.Hour), Added: now,
		},
		{
			ID: vault.NewID(), Kind: vault.KindP12, Name: "Developer ID Application: Driftwood Labs (7QX2K9LM4P)", FileName: "team-devid.p12",
			Data: []byte("sample p12"), Password: "copper-field-7781", Detail: "Developer ID Application · 7QX2K9LM4P",
			Expires: now.Add(1600 * 24 * time.Hour), Added: now,
		},
		{ID: vault.NewID(), Kind: vault.KindSecret, Name: "Notarization app-specific password", Password: "wxyz-abcd-efgh-ijkl", Added: now},
		{ID: vault.NewID(), Kind: vault.KindSecret, Name: "Apple ID for notarytool", Password: "release@driftwood.example", Added: now},
	}
	d.AddStandardSecrets(g)

	for _, a := range d.Apps[:2] {
		d.AddStandardSecrets(a)
	}
}

// sampleClient is a second profile, for another account, with globals
// of the same names holding its own values.
func sampleClient(now time.Time) *vault.Space {
	sp := vault.NewSpace("Northwind (client)", 4)
	sp.Apps = []*vault.App{
		{
			ID: vault.NewID(), Name: "Northwind Field", BundleID: "com.northwind.field", TeamID: "Z9P4M2K7QA", Color: 2, Created: now,
			Items: []*vault.Item{
				{
					ID: vault.NewID(), Kind: vault.KindProfile, Name: "Northwind Field App Store", FileName: "Field.mobileprovision",
					Data: []byte("sample"), Detail: "App Store · com.northwind.field", Expires: now.Add(200 * 24 * time.Hour), Added: now,
				},
			},
		},
	}
	sp.Globals.Items = []*vault.Item{
		{
			ID: vault.NewID(), Kind: vault.KindP12, Name: "Apple Distribution: Northwind Inc (Z9P4M2K7QA)", FileName: "northwind.p12",
			Data: []byte("sample p12"), Password: "north-wind-3310", Detail: "Apple Distribution · Z9P4M2K7QA",
			Expires: now.Add(250 * 24 * time.Hour), Added: now,
		},
	}
	sp.AddStandardSecrets(sp.Globals)

	return sp
}

package vault

import (
	"errors"
	"testing"
)

func TestResolvePreviewMatchesResolve(t *testing.T) {
	t.Parallel()
	file := &Item{ID: "file", Kind: KindFile, Data: []byte("abcdefg"), Password: "example"}
	profile := &Item{ID: "profile", Kind: KindProfile, Data: []byte("ios")}
	a := &App{ID: "app", Items: []*Item{profile}, BundleID: "com.example.app"}
	a.SetSecretProfile("confirmed", profile.ID)
	sp := &Space{Globals: &App{ID: GlobalsID, Items: []*Item{file, {ID: "empty", Kind: KindFile}}}}
	for _, tc := range []struct {
		name        string
		mapping     CISecret
		encodedSize int
		wantErr     error
	}{
		{"shared file", CISecret{Source: SourceBase64, ItemID: file.ID}, 12, nil},
		{"app profile", CISecret{Source: SourceProfile, ID: "confirmed"}, 4, nil},
		{"text", CISecret{Source: SourceText, Value: "fixture"}, 0, nil},
		{"password", CISecret{Source: SourcePassword, ItemID: file.ID}, 0, nil},
		{"bundle ID", CISecret{Source: SourceBundleID}, 0, nil},
		{"empty file", CISecret{Source: SourceBase64, ItemID: "empty"}, 0, ErrNoValue},
		{"removed file", CISecret{Source: SourceBase64, ItemID: "deleted"}, 0, ErrNoItem},
		{"unconfirmed profile", CISecret{Source: SourceProfile, ID: "pending"}, 0, ErrConfirmProfile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, size, err := sp.ResolvePreview(a, &tc.mapping)
			if !errors.Is(err, tc.wantErr) || size != tc.encodedSize {
				t.Fatalf("preview size %d, err %v, want %d, %v", size, err, tc.encodedSize, tc.wantErr)
			}
			value, err := sp.Resolve(a, &tc.mapping)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Resolve error %v, want %v", err, tc.wantErr)
			}
			if size != 0 {
				if got != "" || len(value) != size {
					t.Fatal("file preview must return only the encoded length")
				}
			} else if got != value {
				t.Fatal("preview and resolution disagree")
			}
		})
	}
}

func BenchmarkResolvePreview(b *testing.B) {
	sp := &Space{}
	a := &App{Items: []*Item{{ID: "file", Kind: KindFile, Data: make([]byte, 8<<20)}}}
	s := &CISecret{Source: SourceBase64, ItemID: "file"}
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := sp.ResolvePreview(a, s); err != nil {
			b.Fatal(err)
		}
	}
}

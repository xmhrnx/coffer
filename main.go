// Command coffer keeps the provisioning profiles, certificates,
// passwords and API keys Apple development needs, per app, in an
// encrypted vault protected by system authentication.
package main

import (
	"coffer/internal/selfupdate"
	"coffer/ui"
	"coffer/ui/platform"
	_ "embed"
	"image"
	"log"

	"github.com/xmhrnx/giode/v2"
)

//go:embed assets/icon.png
var icon []byte

func main() {
	ui.ConfigureMemory()
	store, err := platform.OpenVault()
	if err != nil {
		log.Fatal(err)
	}

	var root *ui.Root

	app := giode.New(giode.Config{
		Title:       "Coffer",
		Size:        image.Pt(1180, 780),
		MinSize:     image.Pt(920, 600),
		Resizable:   true,
		Frameless:   platform.OverlayTitleBar,
		NativeFrame: platform.NativeFrame(),
		Center:      true,
		Background:  "theme.background",
		Icon:        icon,
		SingleInstanceLock: &giode.SingleInstanceLock{
			UniqueID: platform.ServiceID,
		},
		OnFileDrop:     func(paths []string) { root.FilesDropped(paths) },
		OnFocusChange:  func(focused bool) { root.FocusChanged(focused) },
		OnSuspend:      func() { root.Suspended() },
		OnShutdown:     func() { root.Shutdown() },
		OnCloseRequest: func() bool { return root.CloseRequested() },
	})

	root, err = ui.New(app, store)
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(selfupdate.Updates.Wrap(app, root.View)); err != nil {
		log.Fatal(err)
	}
}

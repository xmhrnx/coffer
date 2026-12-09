// Command coffer keeps the provisioning profiles, certificates,
// passwords and API keys Apple development needs, per app, in a vault
// unlocked with Touch ID or the Mac's password.
package main

import (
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
	store, err := platform.OpenVault()
	if err != nil {
		log.Fatal(err)
	}

	var root *ui.Root

	app := giode.New(giode.Config{
		Title:      "Coffer",
		Size:       image.Pt(1180, 780),
		MinSize:    image.Pt(920, 600),
		Resizable:  true,
		Frameless:  true,
		Center:     true,
		Background: "theme.background",
		Icon:       icon,
		SingleInstanceLock: &giode.SingleInstanceLock{
			UniqueID: platform.ServiceID,
		},
		OnFileDrop:     func(paths []string) { root.FilesDropped(paths) },
		OnFocusChange:  func(focused bool) { root.FocusChanged(focused) },
		OnSuspend:      func() { root.Suspended() },
		OnCloseRequest: func() bool { return root.CloseRequested() },
	})

	root, err = ui.New(app, store)
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(root.View); err != nil {
		log.Fatal(err)
	}
}

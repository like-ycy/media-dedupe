package appapi

import (
	"errors"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"media-dedupe/internal/config"
	"media-dedupe/internal/updatecore"
	"media-dedupe/internal/version"
)

func (a *App) initUpdates() {
	base := config.AppRoot()
	dir := filepath.Join(base, "updates")
	recoveryErr := updatecore.Recover(dir)
	a.Updates = updatecore.New(updatecore.Options{Project: "media-dedupe", Repo: "like-ycy/media-dedupe", Version: version.Version, PublicKey: "DN180ggvTRh54v8XTr67qUfgrwcmUrTZ2GF2ux3jmpw=", DataDir: dir, AppName: "media-dedupe", ExeName: "media-dedupe",
		Reserve: func(ids []string) (func(), error) {
			a.mu.Lock()
			defer a.mu.Unlock()
			for _, v := range a.scans {
				if v.status.Running {
					return nil, errors.New("正在扫描，请等待任务结束")
				}
			}
			if a.updateReserved {
				return nil, errors.New("正在更新")
			}
			a.updateReserved = true
			return func() { a.mu.Lock(); a.updateReserved = false; a.mu.Unlock() }, nil
		},
		Quit: func() {
			if desktop := application.Get(); desktop != nil {
				desktop.Quit()
			}
		},
		Notify: func(title, message string) {
			if a.ctx == nil {
				return
			}
			if desktop := application.Get(); desktop != nil {
				desktop.Dialog.Warning().SetTitle(title).SetMessage(message).Show()
			}
		},
	})
	if recoveryErr != nil {
		a.Updates.ReportRecoveryError(recoveryErr.Error())
	}
}

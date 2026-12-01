package appapi

import (
	"errors"
	"path/filepath"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"

	"media-dedupe/internal/config"
	"media-dedupe/internal/updatecore"
	"media-dedupe/internal/version"
	"media-dedupe/internal/video"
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
		Quit: func() { wr.Quit(a.ctx) }, PickFile: func() (string, error) {
			return wr.OpenFileDialog(a.ctx, wr.OpenDialogOptions{Title: "选择可执行文件"})
		}, ToolNames: []string{"ffmpeg", "ffprobe"}, ReadTools: func() map[string]string {
			if a.store == nil {
				return nil
			}
			s, _ := a.store.LoadSettings()
			return map[string]string{"ffmpeg": s.FFmpegPath, "ffprobe": s.FFprobePath}
		}, SaveTools: func(values map[string]string) error {
			s, err := a.store.LoadSettings()
			if err != nil {
				return err
			}
			s.FFmpegPath = values["ffmpeg"]
			s.FFprobePath = values["ffprobe"]
			if err = a.store.SaveSettings(s); err != nil {
				return err
			}
			video.ConfigureTools(s.FFmpegPath, s.FFprobePath)
			return nil
		},
	})
	if recoveryErr != nil {
		a.Updates.ReportRecoveryError(recoveryErr.Error())
	}
}

package appmain

import (
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"

	"media-dedupe/frontend"
	"media-dedupe/internal/appapi"
	"media-dedupe/internal/updatecore"
	"media-dedupe/internal/version"
)

// Run boots the Wails desktop app.
func Run() {
	if updatecore.RunHelper() {
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println(version.Version)
		return
	}
	app := appapi.NewApp()

	assets, err := frontend.FS()
	if err != nil {
		log.Fatalf("load frontend: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("media listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	mux := http.NewServeMux()
	mux.Handle("/media/", app)
	srv := &http.Server{Handler: mux}
	go func() {
		if err := srv.Serve(ln); err != nil {
			log.Printf("media server stopped: %v", err)
		}
	}()
	appapi.SetMediaBase(app, fmt.Sprintf("http://127.0.0.1:%d/media", port))

	desktop := application.New(application.Options{
		Name:        "文件去重助手",
		Description: "本机离线文件去重工具",
		Services: []application.Service{
			application.NewService(app),
			application.NewService(app.Updates),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		// v3 discards logs by default in production; keep degraded-path warnings visible.
		Logger: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})),
		OnShutdown: func() {
			_ = srv.Close()
		},
	})
	appapi.SetEmitter(app, func(event string, payload any) {
		desktop.Event.Emit(event, payload)
	})

	desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "文件去重助手",
		Width:            1280,
		Height:           860,
		MinWidth:         980,
		MinHeight:        640,
		URL:              "/",
		BackgroundColour: application.NewRGB(241, 245, 249),
	})

	if err := desktop.Run(); err != nil {
		log.Println(err)
	}
	_ = srv.Close()
}

package main

import (
	"log/slog"

	Frame "github.com/FDUTCH/Frame"
	"github.com/FDUTCH/Frame/event"
	"github.com/df-mc/dragonfly/server"
)

func main() {
	cfg, _ := server.DefaultConfig().Config(slog.Default())
	f := Frame.NewFrame(cfg)
	f.CloseOnProgramEnd()
	defer f.Close()
	f.GeneralBus().Subscribe(event.CancelExplosions)
	f.GeneralBus().Subscribe(func(ev event.PlayerJoinEvent) {
		ev.Player.Message("Hi!")
	})

	f.Run()
}

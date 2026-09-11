package main

import (
	"log/slog"

	Frame "github.com/FDUTCH/Frame"
	"github.com/FDUTCH/Frame/events"
	"github.com/df-mc/dragonfly/server"
)

func main() {
	cfg, _ := server.DefaultConfig().Config(slog.Default())
	f := Frame.NewFrame(cfg)
	f.CloseOnProgramEnd()
	defer f.Close()
	f.GeneralBus().Subscribe(events.CancelExplosions)
	f.GeneralBus().Subscribe(func(ev events.PlayerJoinEvent) {
		ev.Player.Message("Hi!")
	})

	f.Run()
}

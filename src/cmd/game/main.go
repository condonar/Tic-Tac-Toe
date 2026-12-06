package main

import (
	"tictactoe/config"
	"tictactoe/internal/di"

	"go.uber.org/fx"
)

func main() {
	cfg := config.MustLoadConfig()

	fx.New(fx.Supply(cfg), di.Module).Run()
}

package main

import (
	"codeberg.org/kasefuchs/go-kit/log"
	"codeberg.org/kasefuchs/xray-subscription-server/internal/app"
)

type Config struct {
	app.Config `koanf:",squash"`
	Log        log.Config `koanf:"log"`
}

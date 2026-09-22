package app

import (
	"codeberg.org/kasefuchs/go-kit/grpc/client"
	"codeberg.org/kasefuchs/xray-subscription-server/internal/pkg/link"
)

type Config struct {
	Listen   string                     `koanf:"listen"`
	Client   client.Config              `koanf:"client"`
	Inbounds map[string][]link.Metadata `koanf:"inbounds"`
}

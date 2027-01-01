package models

import (
	"github.com/JKG-cpu/Polysent/internal/client"
	"github.com/JKG-cpu/Polysent/internal/data"
)

type App struct {
	TokenStore       *data.TokenStore
	Settings         *data.Settings
	EndPointSettings client.EndPointSettings
	Configured       bool
}

package audio

import "github.com/victorhdchagas/mylife/models"

type Plugin interface {
	Execute(at models.Activity)
	Configure(config ...interface{})
	GetName() string
}

type AudioConfig struct {
	Name     string
	Interval int // segundos
	FilePath string
}

type NotifyConfig struct {
	Name     string
	Interval int
	Duration int
	Phrases  []string
}

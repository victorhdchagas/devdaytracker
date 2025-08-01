package audio

import "github.com/victorhdchagas/mylife/models"

type Plugin interface {
	Execute(at models.Activity)
	Configure(config ...interface{})
	GetPluginType() string
	GetID() int
	SetID(id int)
	GetName() string
	GetConfig() interface{}

	SetConfig(config interface{})
}

// type AudioConfig struct {
// 	Name     string
// 	Interval int // segundos
// 	FilePath string
// }

// type NotifyConfig struct {
// 	Name     string
// 	Interval int
// 	Duration int
// 	Phrases  []string
// }

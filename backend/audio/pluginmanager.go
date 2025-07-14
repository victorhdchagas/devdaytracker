package audio

import (
	"github.com/victorhdchagas/mylife/models"
)

type PluginManager struct {
	plugins map[string]Plugin
}

func NewPluginManager() *PluginManager {
	return &PluginManager{plugins: make(map[string]Plugin)}
}

func (am *PluginManager) AddPlugin(plugin Plugin) {
	am.plugins[plugin.GetName()] = plugin
}

func (am *PluginManager) Execute(at models.Activity) {
	for _, plugin := range am.plugins {
		plugin.Execute(at)
	}
}

func (am *PluginManager) Configure(name string, config ...interface{}) {
	if plugin, ok := am.plugins[name]; ok {
		plugin.Configure(config...)
	}
}

package audio

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/victorhdchagas/mylife/models"
)

type SimpleAudioPlugin struct {
	id          int
	config      *DynamicConfig
	lastPlay    time.Time
	RefreshTime int
}

//	func (p *SimpleAudioPlugin) GetConfig() *DynamicConfig {
//		return nil
//	}
func (p *SimpleAudioPlugin) GetID() int {
	return p.id
}

func (p *SimpleAudioPlugin) SetID(id int) {
	p.id = id
}
func (p *SimpleAudioPlugin) GetPluginType() string {
	return "audioplugin"
}

func (p *SimpleAudioPlugin) Execute(at models.Activity) {
	if p.isActive(at) {
		go p.play()
		p.lastPlay = time.Now()
	}
}

func (p *SimpleAudioPlugin) isActive(at models.Activity) bool {
	rightTarget := false
	interval := p.getNumericData("interval")
	if strings.Contains(p.GetName(), "::") {
		if at.Category == p.GetName()[:len(p.GetName())-2] {
			rightTarget = true
		}
	} else if at.Category == p.GetName() {
		rightTarget = true
	}
	if at.Duration == 0 || interval == 0 {
		return false
	}
	return at.Duration%interval < p.RefreshTime && time.Since(p.lastPlay) >= time.Duration(interval)*time.Second && rightTarget
}

func (p *SimpleAudioPlugin) getNumericData(configField string) int {

	intervalRaw := p.config.Get(configField)
	var interval int
	if intervalRaw != nil {
		switch v := intervalRaw.(type) {
		case int:
			interval = v
		case float64:
			interval = int(v)
		}
	} else {
		interval = 0 // ou algum valor padrão
	}
	return interval
}

func (p *SimpleAudioPlugin) getStringData(configfield string) string {
	value := p.config.Get(configfield)
	if value != nil {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""

}

func (p *SimpleAudioPlugin) play() {
	filepath := p.getStringData("file_path")
	if err := exec.Command("aplay", filepath).Run(); err != nil {
		fmt.Printf("Something wrong at SimpleAudioPlugin.Play\n\t %s\n", err)
	}
}

func (s *SimpleAudioPlugin) Configure(configs ...interface{}) {
	if len(configs) > 0 {
		// if cfg, ok := configs[0].(AudioConfig); ok {
		// 	s.config = cfg
		// }

		if cfg, ok := configs[0].(*DynamicConfig); ok {
			s.config = cfg
		}
	}
}

func (s *SimpleAudioPlugin) GetConfig() interface{} {
	return s.config.GetValues()
}

func (s *SimpleAudioPlugin) SetConfig(config interface{}) {

	if cfg, ok := config.(*DynamicConfig); ok {
		s.config = cfg
	}
}
func (p *SimpleAudioPlugin) GetName() string {
	return p.config.Name
}

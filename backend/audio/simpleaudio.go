package audio

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/victorhdchagas/mylife/models"
)

type SimpleAudioPlugin struct {
	config      AudioConfig
	lastPlay    time.Time
	RefreshTime int
}

func (p *SimpleAudioPlugin) Execute(at models.Activity) {
	if p.isActive(at) {
		go p.play()
		p.lastPlay = time.Now()
	}
}

func (p *SimpleAudioPlugin) isActive(at models.Activity) bool {
	rightTarget := false
	if strings.Contains(p.GetName(), "::") {
		if at.Category == p.GetName()[:len(p.GetName())-2] {
			rightTarget = true
		}
	} else if at.Category == p.GetName() {
		rightTarget = true
	}
	return at.Duration%p.config.Interval < p.RefreshTime && time.Since(p.lastPlay) >= time.Duration(p.config.Interval)*time.Second && rightTarget
}

func (p *SimpleAudioPlugin) play() {
	if err := exec.Command("aplay", p.config.FilePath).Run(); err != nil {
		fmt.Printf("Something wrong at SimpleAudioPlugin.Play\n\t %s\n", err)
	}
}

func (s *SimpleAudioPlugin) Configure(configs ...interface{}) {
	if len(configs) > 0 {
		if cfg, ok := configs[0].(AudioConfig); ok {
			s.config = cfg
		}
	}
}
func (p *SimpleAudioPlugin) GetName() string {
	return p.config.Name
}

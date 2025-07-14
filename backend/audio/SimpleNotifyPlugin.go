package audio

import (
	"fmt"
	"math/rand"
	"os/exec"
	"strings"
	"time"

	"github.com/victorhdchagas/mylife/models"
)

type SimpleNotifyPlugin struct {
	Config      *DynamicConfig
	lastPlay    time.Time
	RefreshTime int
}

func (p *SimpleNotifyPlugin) Execute(at models.Activity) {

	phrases := p.Config.Get("notify_phrases").([]string)
	duration := p.Config.Get("notify_duration").(int)
	if p.isActive(at.Category) {
		phrase := phrases[rand.Intn(len(phrases))]
		if err := exec.Command("notify-send", "-a", fmt.Sprintf("My Life - %s (%s)", at.Category, at.SpecificActivity), "-t", fmt.Sprint(duration), "-e", fmt.Sprintf("'%s'", phrase)).Run(); err != nil {
			fmt.Printf("Something wrong at SimpleNotifyPlugin.Play\n\t %s\n", err)
		}
		p.lastPlay = time.Now()
	}
}

func (p *SimpleNotifyPlugin) isActive(category string) bool {
	interval := p.Config.Get("notify_interval").(int)
	duration := p.Config.Get("notify_duration").(int)

	rightTarget := false
	if strings.Contains(p.GetName(), "::") {
		if category == p.GetName()[:len(p.GetName())-2] {
			rightTarget = true
		}
	} else if category == p.GetName() {
		rightTarget = true
	}
	return duration%interval < p.RefreshTime && time.Since(p.lastPlay) >= time.Duration(interval)*time.Second && rightTarget
}

func (s *SimpleNotifyPlugin) Configure(configs ...interface{}) {
	if len(configs) > 0 {
		if cfg, ok := configs[0].(*DynamicConfig); ok {
			s.Config = cfg
		}
	}
}
func (p *SimpleNotifyPlugin) GetName() string {
	return p.Config.Name
}

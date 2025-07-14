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
	config      NotifyConfig
	lastPlay    time.Time
	RefreshTime int
}

func (p *SimpleNotifyPlugin) Execute(at models.Activity) {
	if p.isActive(at) {
		phrase := p.config.Phrases[rand.Intn(len(p.config.Phrases))]
		if err := exec.Command("notify-send", "-a", fmt.Sprintf("My Life - %s (%s)", at.Category, at.SpecificActivity), "-t", fmt.Sprint(p.config.Duration), "-e", fmt.Sprintf("'%s'", phrase)).Run(); err != nil {
			fmt.Printf("Something wrong at SimpleNotifyPlugin.Play\n\t %s\n", err)
		}
		p.lastPlay = time.Now()
	}
}

func (p *SimpleNotifyPlugin) isActive(at models.Activity) bool {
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

func (s *SimpleNotifyPlugin) Configure(configs ...interface{}) {
	if len(configs) > 0 {
		if cfg, ok := configs[0].(NotifyConfig); ok {
			s.config = cfg
		}
	}
}
func (p *SimpleNotifyPlugin) GetName() string {
	return p.config.Name
}

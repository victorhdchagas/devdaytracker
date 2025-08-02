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
	id          int
	Config      *DynamicConfig
	lastPlay    time.Time
	RefreshTime int
}

func (p *SimpleNotifyPlugin) GetID() int {
	return p.id
}

func (p *SimpleNotifyPlugin) SetID(id int) {
	p.id = id
}
func (p *SimpleNotifyPlugin) GetPluginType() string {
	return "notifyplugin"
}

func (p *SimpleNotifyPlugin) Execute(at models.Activity) {

	phrases, ok := p.Config.Get("phrases").([]string)
	if !ok {
		phrasesInterface, ok := p.Config.Get("phrases").([]interface{})
		if !ok {
			fmt.Println("Error: 'phrases' is not a valid slice type")
			return
		}

		phrases = make([]string, len(phrasesInterface))
		for i, v := range phrasesInterface {
			str, ok := v.(string)
			if !ok {
				fmt.Printf("Error: element at index %d is not a string\n", i)
				return
			}
			phrases[i] = str
		}
	}

	duration := p.getNumericData("duration")

	if p.isActive(at.Category) {
		phrase := phrases[rand.Intn(len(phrases))]
		if err := exec.Command("notify-send", "-a", fmt.Sprintf("My Life - %s (%s)", at.Category, at.SpecificActivity), "-t", fmt.Sprint((duration * 1000)), "-e", fmt.Sprintf("'%s'", phrase)).Run(); err != nil {
			fmt.Printf("Something wrong at SimpleNotifyPlugin.Play\n\t %s\n", err)
		}
		p.lastPlay = time.Now()
	}
}
func (p *SimpleNotifyPlugin) isActive(category string) bool {
	interval := p.getNumericData("interval")
	duration := p.getNumericData("duration")

	rightTarget := false
	if strings.Contains(p.GetName(), "::") {
		if category == p.GetName()[:len(p.GetName())-2] {
			rightTarget = true
		}
	} else if category == p.GetName() {
		rightTarget = true
	}
	return (duration*1000)%interval < p.RefreshTime && time.Since(p.lastPlay) >= time.Duration(interval)*time.Second && rightTarget
}

func (s *SimpleNotifyPlugin) Configure(configs ...interface{}) {
	if len(configs) > 0 {
		if cfg, ok := configs[0].(*DynamicConfig); ok {
			s.Config = cfg
		}
	}
}

func (p *SimpleNotifyPlugin) getNumericData(configField string) int {

	intervalRaw := p.Config.Get(configField)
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

func (s *SimpleNotifyPlugin) GetConfig() interface{} {
	return s.Config.GetValues()
}

func (s *SimpleNotifyPlugin) SetConfig(config interface{}) {
	if cfg, ok := config.(*DynamicConfig); ok {
		s.Config = cfg
	}
}
func (p *SimpleNotifyPlugin) GetName() string {
	return p.Config.Name
}

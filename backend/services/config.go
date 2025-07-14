package services

import (
	"database/sql"
	"sync"

	"github.com/victorhdchagas/mylife/models"
)

var (
	activities      map[string]models.ActivityInterval
	activitiesMutex sync.RWMutex
)

type ConfigService struct {
	db *sql.DB
}

func NewConfigService(db *sql.DB) *ConfigService {
	return &ConfigService{db}
}

func (cfg *ConfigService) GetConfig() (*models.Config, error) {
	var toReturn models.Config
	rows, err := cfg.db.Query("SELECT id,interval,audiofile FROM config_activities")
	if err != nil {
		return nil, err
	}
	if activities == nil {
		activities = map[string]models.ActivityInterval{}
	}

	defer rows.Close()
	for rows.Next() {
		var activityInterval models.ActivityInterval
		var key string
		rows.Scan(&key, &activityInterval.Interval, &activityInterval.AudioFile)
		activitiesMutex.Lock()
		activities[key] = activityInterval
		activitiesMutex.Unlock()
	}
	toReturn.Activities = &activities

	return &toReturn, nil

}

func (cfg *ConfigService) UpdateConfig(key string, interval int, audioFile string) error {
	if _, err := cfg.db.Exec("UPDATE config_activities set id = ?, interval = ?, audiofile = ?", key, interval, audioFile); err != nil {
		return err
	}
	activityInterval := models.ActivityInterval{
		Interval: interval, AudioFile: audioFile,
	}
	activitiesMutex.Lock()
	activities[key] = activityInterval
	activitiesMutex.Unlock()

	return nil
}

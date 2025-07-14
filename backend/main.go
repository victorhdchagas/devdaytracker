package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/shirou/gopsutil/process"
	"github.com/victorhdchagas/mylife/audio"
	"github.com/victorhdchagas/mylife/server"
	"github.com/victorhdchagas/mylife/services"
)

func getMotivationalPhrases() []string {
	resp, err := http.Get("https://moraislucas.github.io/MeMotive/phrases.json")
	if err != nil {
		return []string{"Continue tentando, você está indo bem!"}
	}
	type response struct {
		Id     int    `json:"id"`
		Quote  string `json:"quote"`
		Author string `json:"Author"`
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []string{"Continue tentando, você está indo bem!"}
	}
	var ResponseMapped []response
	if err := json.Unmarshal(body, &ResponseMapped); err != nil {
		return []string{"Continue tentando, você está indo bem!"}
	}
	if len(ResponseMapped) == 0 {
		return []string{"Continue tentando, você está indo bem!"}
	}
	var toReturn []string
	for _, data := range ResponseMapped {
		toReturn = append(toReturn, fmt.Sprintf("%s - %s", data.Quote, data.Author))
	}
	return toReturn
}

func main() {
	var phrases []string
	// Inicializa banco de dados
	db, err := sql.Open("sqlite3", "activities.db")
	if err != nil {
		log.Fatal("Error opening database:", err)
	}
	defer db.Close()

	// Cria tabela se não existir
	createTable := `
	CREATE TABLE IF NOT EXISTS routine_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		category TEXT NOT NULL,
		specific_activity TEXT,
		date TEXT NOT NULL,
		duration INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE TABLE IF NOT EXISTS config_activities (
		id  TEXT	PRIMARY KEY UNIQUE,
		interval INTEGER DEFAULT 0,
		audiofile TEXT DEFAULT 'spell-burst.wav'
	)
	`

	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatal("Error creating table:", err)
	}

	// Cria índices para melhor performance
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_routine_date ON routine_entries(date);",
		"CREATE INDEX IF NOT EXISTS idx_routine_category ON routine_entries(category);",
		"CREATE INDEX IF NOT EXISTS idx_routine_date_category ON routine_entries(date, category);",
	}

	for _, index := range indexes {
		if _, err := db.Exec(index); err != nil {
			log.Printf("Warning: Could not create index: %v", err)
		}
	}

	phrases = getMotivationalPhrases()
	pluginManager := audio.NewPluginManager()
	audioPlugin := audio.SimpleAudioPlugin{RefreshTime: 2}
	audioConfig := audio.AudioConfig{Name: "Games::", Interval: 3600, FilePath: "./assets/spell-burst.wav"}
	notifyPlugin := audio.SimpleNotifyPlugin{RefreshTime: 2}
	youtubeAudioPlugin := audio.SimpleAudioPlugin{RefreshTime: 2}
	youtubeAudioConfig := audio.AudioConfig{Name: "Social Media", Interval: 1800, FilePath: "./assets/spell-burst.wav"}
	// NotifyConfig := audio.NotifyConfig{Name: "Working", Interval: 300, Phrases: phrases, Duration: 6000}
	config := audio.NewDynamicConfig("Working")
	config.Set("notify_phrases", phrases)
	config.Set("notify_interval", 30)
	config.Set("notify_duration", 6000)
	audioPlugin.Configure(audioConfig)
	youtubeAudioPlugin.Configure(youtubeAudioConfig)
	notifyPlugin.Configure(config)
	pluginManager.AddPlugin(&audioPlugin)
	pluginManager.AddPlugin(&youtubeAudioPlugin)
	pluginManager.AddPlugin(&notifyPlugin)

	// Cria o activity tracker
	tracker := services.NewActivityTracker(db, pluginManager)

	// Cria o servidor HTTP
	httpServer := server.NewServer(db, 8080)

	// Usa WaitGroup para gerenciar as goroutines
	var wg sync.WaitGroup

	// Inicia o activity tracker em uma goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Println("Activity tracker started...")

		for {
			processes, err := process.Processes()
			if err != nil {
				log.Printf("Error getting processes: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			tracker.UpdateActivities(processes)
			time.Sleep(1 * time.Second)
		}
	}()

	// Inicia o servidor HTTP em uma goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := httpServer.Start(); err != nil {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	// Aguarda ambas as goroutines
	wg.Wait()
}

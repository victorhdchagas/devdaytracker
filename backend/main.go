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
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	var total int
	err = db.QueryRow("SELECT COUNT(*) FROM routine_entries").Scan(&total)
	if err != nil {
		log.Printf("Error counting routine_entries: %v", err)
	} else {
		log.Printf("Total de itens na tabela routine_entries: %d", total)
	}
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
	);

	CREATE TABLE IF NOT EXISTS config_plugins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		config TEXT,
		kind TEXT DEFAULT 'audio'
	);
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
	pluginManager := audio.NewPluginManager(db)
	// gameAudioPlugin := audio.SimpleAudioPlugin{RefreshTime: 2}
	// gamesAudioConfig := audio.NewDynamicConfig("Games::")
	// gamesAudioConfig.Set("file_path", "./assets/spell-burst.wav")
	// gamesAudioConfig.Set("interval", 3600)
	// gameAudioPlugin.Configure(gamesAudioConfig)
	// pluginManager.AddPlugin(&gameAudioPlugin)
	// socialMediaAudioPlugin := audio.SimpleAudioPlugin{RefreshTime: 2}
	// socialMediaAudioConfig := audio.NewDynamicConfig("Social Media")
	// socialMediaAudioConfig.Set("file_path", "./assets/spell-burst.wav")
	// socialMediaAudioConfig.Set("interval", 100)
	// socialMediaAudioPlugin.Configure(socialMediaAudioConfig)
	// pluginManager.AddPlugin(&socialMediaAudioPlugin)

	notifyPlugin := audio.SimpleNotifyPlugin{RefreshTime: 2}
	config := audio.NewDynamicConfig("Working")
	config.Set("phrases", phrases)
	config.Set("interval", 30)
	config.Set("duration", 6)
	notifyPlugin.Configure(config)
	notifyPlugin.SetID(999) // Define um ID fixo para o plugin de notificação
	pluginManager.AddPlugin(&notifyPlugin)
	if err := pluginManager.LoadDatabase(); err != nil {
		log.Fatalf("Error loading plugins from database: %v", err)
	}

	// Cria o activity tracker
	tracker := services.NewActivityTracker(db, pluginManager)

	// Cria o servidor HTTP
	httpServer := server.NewServer(db, 2236, pluginManager)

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

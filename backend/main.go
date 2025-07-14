package main

import (
	"database/sql"
	"log"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/shirou/gopsutil/process"
	"github.com/victorhdchagas/mylife/server"
	"github.com/victorhdchagas/mylife/services"
)

func main() {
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
	);`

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

	// Cria o activity tracker
	tracker := services.NewActivityTracker(db)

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

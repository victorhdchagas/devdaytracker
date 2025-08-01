package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

// RoutineEntry representa uma entrada de rotina
type RoutineEntry struct {
	ID               int    `json:"id"`
	Category         string `json:"activity"`
	SpecificActivity string `json:"specificActivity"`
	Date             string `json:"date"`
	Duration         int    `json:"duration"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

// RoutineHandler gerencia as requisições relacionadas às rotinas
type RoutineHandler struct {
	db *sql.DB
}

// NewRoutineHandler cria uma nova instância do RoutineHandler
func NewRoutineHandler(db *sql.DB) *RoutineHandler {
	return &RoutineHandler{db: db}
}

// GetRoutineEntries retorna as entradas de rotina
func (rh *RoutineHandler) GetRoutineEntries(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Parâmetros de query
	dateParam := r.URL.Query().Get("date")
	categoryParam := r.URL.Query().Get("category")
	limitParam := r.URL.Query().Get("limit")

	// Constrói a query base
	query := `
		SELECT id, category, specific_activity, date, duration, 
			   created_at, updated_at 
		FROM routine_entries 
		WHERE 1=1`

	args := []interface{}{}

	// Adiciona filtros condicionais
	if dateParam != "" {
		query += " AND date = "
		args = append(args, dateParam)
	} else {

		currentDate := time.Now().Format("2006-01-02")
		query += " AND date = ?"
		args = append(args, currentDate)
	}

	if categoryParam != "" {
		query += " AND category = ?"
		args = append(args, categoryParam)
	}

	// Ordenação
	query += " ORDER BY date DESC, duration DESC"

	// Adiciona limite se especificado
	if limitParam != "" {
		if limit, err := strconv.Atoi(limitParam); err == nil && limit > 0 {
			query += " LIMIT ?"
			args = append(args, limit)
		}
	}

	// Executa a query
	rows, err := rh.db.Query(query, args...)
	if err != nil {
		log.Printf("Error querying routine entries: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Processa os resultados
	var entries []RoutineEntry
	for rows.Next() {
		var entry RoutineEntry
		err := rows.Scan(
			&entry.ID,
			&entry.Category,
			&entry.SpecificActivity,
			&entry.Date,
			&entry.Duration,
			&entry.CreatedAt,
			&entry.UpdatedAt,
		)
		if err != nil {
			log.Printf("Error scanning routine entry: %v", err)
			continue
		}
		entries = append(entries, entry)
	}

	// Retorna os resultados como JSON
	if err := json.NewEncoder(w).Encode(entries); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// GetRoutineStats retorna estatísticas das rotinas
func (rh *RoutineHandler) GetRoutineStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	dateParam := r.URL.Query().Get("date")
	if dateParam == "" {
		dateParam = time.Now().Format("2006-01-02")
	}

	// Query para estatísticas por categoria
	query := `
		SELECT category, 
			   SUM(duration) as total_duration,
			   COUNT(*) as entry_count
		FROM routine_entries 
		WHERE date = ?
		GROUP BY category
		ORDER BY total_duration DESC`

	rows, err := rh.db.Query(query, dateParam)
	if err != nil {
		log.Printf("Error querying routine stats: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type CategoryStats struct {
		Category      string `json:"category"`
		TotalDuration int    `json:"total_duration"`
		EntryCount    int    `json:"entry_count"`
	}

	var stats []CategoryStats
	for rows.Next() {
		var stat CategoryStats
		err := rows.Scan(&stat.Category, &stat.TotalDuration, &stat.EntryCount)
		if err != nil {
			log.Printf("Error scanning routine stats: %v", err)
			continue
		}
		stats = append(stats, stat)
	}

	result := map[string]interface{}{
		"date":       dateParam,
		"categories": stats,
	}

	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

package services

import (
	"database/sql"
	"log"
	"time"

	"github.com/shirou/gopsutil/process"
	"github.com/victorhdchagas/mylife/audio"
	"github.com/victorhdchagas/mylife/models"
)

const refreshTime = 2 // segundos

// ActivityTracker rastreia atividades dos processos
type ActivityTracker struct {
	db                *sql.DB
	activities        map[string]*models.Activity
	lastUpdate        time.Time
	currentProcessKey string

	// Services
	windowService  *WindowService
	processService *ProcessService
	gameDetector   *GameDetector

	pluginManager *audio.PluginManager
}

// NewActivityTracker cria uma nova instância do ActivityTracker
func NewActivityTracker(db *sql.DB, pluginManager *audio.PluginManager) *ActivityTracker {
	windowService := NewWindowService()
	processService := NewProcessService()
	gameDetector := NewGameDetector(processService, windowService)

	return &ActivityTracker{
		db:             db,
		activities:     make(map[string]*models.Activity),
		lastUpdate:     time.Now(),
		windowService:  windowService,
		processService: processService,
		gameDetector:   gameDetector,
		pluginManager:  pluginManager,
	}
}

// UpdateActivities atualiza as atividades baseado nos processos atuais (função original refatorada)
func (at *ActivityTracker) UpdateActivities(processes []*process.Process) {
	currentTime := time.Now()
	currentDate := currentTime.Format("2006-01-02")

	if currentTime.Sub(at.lastUpdate) < refreshTime*time.Second {
		return
	}

	timeSinceLastUpdate := currentTime.Sub(at.lastUpdate)
	at.lastUpdate = currentTime

	// Get the active window title and PID
	activeWindowTitle, activeWindowPID, err := at.windowService.GetActiveWindowInfo()
	if err != nil {
		log.Println(err)
		return
	}

	// Debug: log da janela ativa
	log.Printf("Active window: PID=%d, Title=%s", activeWindowPID, activeWindowTitle)

	// Detecta qual processo está ativo agora
	var activeKey string
	activeProcessFound := false

	// Primeiro, atualiza a duração do processo que estava ativo
	if at.currentProcessKey != "" {
		if entry, exists := at.activities[at.currentProcessKey]; exists {
			duration := entry.Duration + int(timeSinceLastUpdate.Seconds())
			_, err = at.db.Exec(`
				UPDATE routine_entries 
				SET duration = ?
				WHERE id = ?
			`, duration, entry.ID)
			if err != nil {
				log.Println("Error updating duration:", err)
			}

			entry.Duration = duration
			at.activities[at.currentProcessKey] = entry
		}
	}

	// Verifica outros processos primeiro (browsers, editores, etc.)
	for _, proc := range processes {
		name, err := proc.Name()
		if err != nil {
			continue
		}

		category := at.processService.CategorizeProcess(name)
		specificActivity := ""

		if category == "Browser" && proc.Pid == activeWindowPID {
			if at.processService.IsSocialMediaSite(activeWindowTitle) {
				category = "Social Media"
				specificActivity = at.processService.GetSocialMediaName(activeWindowTitle)
			}
			key := at.mountKeyPair(category, specificActivity)
			activeKey = key
			activeProcessFound = true
			at.updateOrCreateEntry(key, category, specificActivity, currentDate, currentTime)
			break // Encontrou o processo ativo, não precisa continuar
		} else if category == "Working" && proc.Pid == activeWindowPID {
			key := at.mountKeyPair(category, specificActivity)
			activeKey = key
			activeProcessFound = true
			at.updateOrCreateEntry(key, category, specificActivity, currentDate, currentTime)
			break // Encontrou o processo ativo, não precisa continuar
		}
	}

	// Apenas verifica jogos Steam se não encontrou outro processo ativo
	if !activeProcessFound {
		gameProc, gameName := at.gameDetector.FindMainGameProcess(processes, activeWindowTitle, activeWindowPID)
		if gameProc != nil && gameName != "" {
			category := "Games"
			specificActivity := gameName
			key := at.mountKeyPair(category, specificActivity)

			// Debug: log do processo do jogo
			log.Printf("Game found: PID=%d, Name=%s", gameProc.Pid, gameName)

			// Atualiza ou cria entrada para o jogo
			at.updateOrCreateEntry(key, category, specificActivity, currentDate, currentTime)
			activeKey = key
			activeProcessFound = true
		}
	}

	// Atualiza o lastCheck de todos os processos
	now := time.Now()
	for key, entry := range at.activities {
		entry.LastCheck = &now
		at.activities[key] = entry
	}
	log.Printf("Updated last check for %d activities", len(at.activities))

	// Atualiza o processo ativo atual
	if activeProcessFound {
		at.currentProcessKey = activeKey
		at.pluginManager.ExecuteAll(*at.activities[activeKey])
	} else {
		at.currentProcessKey = ""
	}
}

// mountKeyPair monta a chave para uma atividade
func (at *ActivityTracker) mountKeyPair(category, specificActivity string) string {
	key := models.ActivityKey{
		Category:         category,
		SpecificActivity: specificActivity,
	}
	return key.String()
}
func (at *ActivityTracker) updateOrCreateEntry(key, category, specificActivity, currentDate string, currentTime time.Time) {
	// Verifica se a entrada já existe no cache local
	if entry, exists := at.activities[key]; exists {
		// Atualiza entrada existente apenas o timestamp
		entry.LastCheck = &currentTime
		at.activities[key] = entry
		log.Printf("Updated existing activity: %s", key)
	} else {
		// Antes de criar, verifica se existe no banco (caso não tenha sido carregado)
		var existingID int
		var existingDuration int
		err := at.db.QueryRow(`
			SELECT id, duration FROM routine_entries 
			WHERE category = ? AND specific_activity = ? AND date = ?
		`, category, specificActivity, currentDate).Scan(&existingID, &existingDuration)

		if err == sql.ErrNoRows {
			// Não existe, cria nova entrada
			result, err := at.db.Exec(`
				INSERT INTO routine_entries (category, specific_activity, date, duration, created_at, updated_at)
				VALUES (?, ?, ?, 0, ?, ?)
			`, category, specificActivity, currentDate, currentTime, currentTime)

			if err != nil {
				log.Printf("Error creating new entry: %v", err)
				return
			}

			id, err := result.LastInsertId()
			if err != nil {
				log.Printf("Error getting last insert ID: %v", err)
				return
			}

			// Adiciona à cache local
			at.activities[key] = &models.Activity{
				ID:               int(id),
				Category:         category,
				SpecificActivity: specificActivity,
				Date:             currentDate,
				Duration:         0,
				LastCheck:        &currentTime,
			}

			log.Printf("Created new activity: %s (ID: %d)", key, id)
		} else if err != nil {
			log.Printf("Error checking existing entry: %v", err)
		} else {
			// Existe no banco mas não estava no cache, adiciona ao cache
			at.activities[key] = &models.Activity{
				ID:               existingID,
				Category:         category,
				SpecificActivity: specificActivity,
				Date:             currentDate,
				Duration:         existingDuration,
				LastCheck:        &currentTime,
			}

			log.Printf("Loaded existing activity from DB: %s (ID: %d, Duration: %d)", key, existingID, existingDuration)
		}
	}
}

func (at *ActivityTracker) loadTodayActivities() {
	currentDate := time.Now().Format("2006-01-02")

	rows, err := at.db.Query(`
		SELECT id, category, specific_activity, date, duration, updated_at
		FROM routine_entries 
		WHERE date = ?
	`, currentDate)

	if err != nil {
		log.Printf("Error loading today's activities: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var activity models.Activity
		var updatedAt time.Time
		var specificActivity sql.NullString

		err := rows.Scan(
			&activity.ID,
			&activity.Category,
			&specificActivity,
			&activity.Date,
			&activity.Duration,
			&updatedAt,
		)

		if err != nil {
			log.Printf("Error scanning activity: %v", err)
			continue
		}

		// Trata campo nullable
		if specificActivity.Valid {
			activity.SpecificActivity = specificActivity.String
		}

		activity.LastCheck = &updatedAt

		// Cria a chave e adiciona ao mapa
		key := at.mountKeyPair(activity.Category, activity.SpecificActivity)
		at.activities[key] = &activity
	}

	log.Printf("Loaded %d existing activities for today", len(at.activities))
}

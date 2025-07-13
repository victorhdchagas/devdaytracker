package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/shirou/gopsutil/process"
)

var (
	currentProcessKey string
)

type RoutineEntry struct {
	ID               int        `json:"id"`
	Activity         string     `json:"activity"`
	SpecificActivity string     `json:"specific_activity"`
	Duration         int        `json:"duration"`
	Date             string     `json:"date"`
	StartTime        time.Time  `json:"startTime,omitempty"`
	LastCheck        *time.Time `json:"lastCheck,omitempty"`
}

type ProcessCategory struct {
	Name     string
	Category string
}

var processCategories = []ProcessCategory{
	{Name: "firefox", Category: "Browser"},
	{Name: "chrome", Category: "Browser"},
	{Name: "chromium", Category: "Browser"},
	{Name: "code", Category: "Working"},
}

const refreshTime = 3

func categorizeProcess(name string) string {
	for _, cat := range processCategories {
		if name == cat.Name {
			return cat.Category
		}
	}
	return "Other"
}

func isGameProcess(pid int32) bool {
	proc, err := process.NewProcess(pid)
	if err != nil {
		return false
	}
	cmdline, err := proc.Cmdline()
	if err != nil {
		return false
	}
	return containsSubstring(cmdline, "SteamLaunch")
}

func containsSubstring(s, substring string) bool {
	return strings.Contains(s, substring)
}

func getGameNameFromCmdline(cmdline string) string {
	if strings.Contains(cmdline, "SteamLaunch AppId=") {
		parts := strings.Split(cmdline, "SteamLaunch AppId=")
		if len(parts) > 1 {
			appIdPart := strings.TrimSpace(parts[1])

			var gamePath string
			if strings.HasPrefix(appIdPart, "\"") {
				endQuote := strings.Index(appIdPart[1:], "\"")
				if endQuote != -1 {
					gamePath = appIdPart[1 : endQuote+1]
				}
			} else {
				spaceIndex := strings.Index(appIdPart, " ")
				if spaceIndex != -1 {
					gamePath = appIdPart[:spaceIndex]
				} else {
					gamePath = appIdPart
				}
			}

			if gamePath != "" {
				pathParts := strings.Split(gamePath, "/")
				if len(pathParts) > 0 {
					gameName := pathParts[len(pathParts)-1]

					// Remove extensões comuns
					extensions := []string{".exe", ".sh", ".bin", ".vdf"}
					for _, ext := range extensions {
						gameName = strings.TrimSuffix(gameName, ext)
					}

					// Se o nome é apenas números (AppID), retorna vazio para ser filtrado
					if isNumeric(gameName) {
						return ""
					}

					// Filtra nomes que não são jogos reais
					if strings.Contains(strings.ToLower(gameName), "script") ||
						strings.Contains(strings.ToLower(gameName), "evaluator") ||
						strings.Contains(strings.ToLower(gameName), "launcher") ||
						strings.Contains(strings.ToLower(gameName), "compat") ||
						strings.Contains(strings.ToLower(gameName), "entry-point") ||
						strings.Contains(strings.ToLower(gameName), "runtime") ||
						len(gameName) < 3 {
						return ""
					}

					return gameName
				}
			}
		}
	}
	return ""
}

// Função auxiliar para verificar se uma string é numérica
func isNumeric(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
func findMainGameProcess(processes []*process.Process, activeWindowTitle string, activeWindowPID int32) (*process.Process, string) {
	var steamLaunchProc *process.Process
	var gameName string

	// Primeiro verifica se a janela ativa é realmente um jogo
	// Se for um browser, terminal, ou aplicativo conhecido, não considera como jogo
	if strings.Contains(strings.ToLower(activeWindowTitle), "visual studio") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "firefox") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "chrome") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "chromium") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "terminal") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "code") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "claude") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "github") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "stackoverflow") ||
		strings.Contains(strings.ToLower(activeWindowTitle), "google") {
		return nil, ""
	}

	// Verifica se existe um processo Steam relacionado E se a janela ativa pode ser um jogo
	for _, proc := range processes {
		if isGameProcess(proc.Pid) {
			steamLaunchProc = proc

			// Tenta obter o nome do jogo da linha de comando
			cmdline, err := proc.Cmdline()
			if err == nil {
				extractedName := getGameNameFromCmdline(cmdline)
				if extractedName != "Unknown Game" && extractedName != "" {
					gameName = extractedName
					break
				}
			}

			// Se não conseguiu extrair da linha de comando, tenta usar o título da janela
			// mas apenas se parecer ser um jogo (não contém URLs, extensões, etc.)
			if gameName == "" && len(activeWindowTitle) > 3 &&
				!strings.Contains(activeWindowTitle, "http") &&
				!strings.Contains(activeWindowTitle, ".com") &&
				!strings.Contains(activeWindowTitle, ".org") &&
				!strings.Contains(activeWindowTitle, " - ") { // Evita títulos de browsers como "Site - Chrome"
				gameName = strings.TrimSpace(activeWindowTitle)
			}
		}
	}

	// Só retorna se conseguiu identificar um nome de jogo válido
	if steamLaunchProc != nil && gameName != "" {
		// Verifica se o processo Steam está relacionado com a janela ativa
		// Seja por PID ou por nome do jogo no título
		isGameActive := steamLaunchProc.Pid == activeWindowPID ||
			strings.Contains(strings.ToLower(activeWindowTitle), strings.ToLower(gameName))

		if isGameActive {
			return steamLaunchProc, gameName
		}
	}

	return nil, ""
}

func getActiveWindowTitle() (string, int32, error) {
	// Get window name
	cmd := exec.Command("xdotool", "getactivewindow", "getwindowname")
	output, err := cmd.Output()
	if err != nil {
		return "", 0, fmt.Errorf("error getting active window title: %v", err)
	}
	title := strings.TrimSpace(string(output))

	// Get window PID
	cmd = exec.Command("xdotool", "getactivewindow", "getwindowpid")
	pidOutput, err := cmd.Output()
	if err != nil {
		return title, 0, fmt.Errorf("error getting active window PID: %v", err)
	}
	pidStr := strings.TrimSpace(string(pidOutput))
	var pid int32
	_, err = fmt.Sscanf(pidStr, "%d", &pid)
	if err != nil {
		return title, 0, fmt.Errorf("error parsing window PID: %v", err)
	}

	return title, pid, nil
}

func isSocialMediaSite(title string) bool {
	socialMediaSites := []string{"X", "YouTube", "Facebook", "Twitter", "Instagram"}
	for _, site := range socialMediaSites {
		if strings.Contains(strings.ToLower(title), strings.ToLower(site)) {
			return true
		}
	}
	return false
}

func getSocialMediaName(title string) string {
	socialMediaSites := []string{"YouTube", "Facebook", "Twitter", "Instagram", "X"}
	for _, site := range socialMediaSites {
		if strings.Contains(strings.ToLower(title), strings.ToLower(site)) {
			return site
		}
	}
	return "Unknown Social Media"
}

type ActivityTracker struct {
	db         *sql.DB
	activities map[string]RoutineEntry
	lastUpdate time.Time
}

func newActivityTracker(db *sql.DB) *ActivityTracker {
	at := &ActivityTracker{
		db:         db,
		activities: make(map[string]RoutineEntry),
		lastUpdate: time.Now(),
	}
	at.setupMemory()
	return at
}

func mountKeyPair(category, activity string) string {
	sb := strings.Builder{}
	sb.Write([]byte(category))
	sb.Write([]byte(activity))
	return sb.String()
}
func (at *ActivityTracker) updateActivities(processes []*process.Process) {
	currentTime := time.Now()
	currentDate := currentTime.Format("2006-01-02")

	if currentTime.Sub(at.lastUpdate) < refreshTime*time.Second {
		return
	}

	timeSinceLastUpdate := currentTime.Sub(at.lastUpdate)
	at.lastUpdate = currentTime

	// Get the active window title and PID
	activeWindowTitle, activeWindowPID, err := getActiveWindowTitle()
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
	if currentProcessKey != "" {
		if entry, exists := at.activities[currentProcessKey]; exists {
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
			at.activities[currentProcessKey] = entry
		}
	}

	// Verifica outros processos primeiro (browsers, editores, etc.)
	for _, proc := range processes {
		name, err := proc.Name()
		if err != nil {
			continue
		}

		category := categorizeProcess(name)
		specificActivity := ""

		if category == "Browser" && proc.Pid == activeWindowPID {
			if isSocialMediaSite(activeWindowTitle) {
				category = "Social Media"
				specificActivity = getSocialMediaName(activeWindowTitle)
			}
			key := mountKeyPair(category, specificActivity)
			activeKey = key
			activeProcessFound = true
			at.updateOrCreateEntry(key, category, specificActivity, currentDate, currentTime)
			break // Encontrou o processo ativo, não precisa continuar
		} else if category == "Working" && proc.Pid == activeWindowPID {
			key := mountKeyPair(category, specificActivity)
			activeKey = key
			activeProcessFound = true
			at.updateOrCreateEntry(key, category, specificActivity, currentDate, currentTime)
			break // Encontrou o processo ativo, não precisa continuar
		}
	}

	// Apenas verifica jogos Steam se não encontrou outro processo ativo
	if !activeProcessFound {
		gameProc, gameName := findMainGameProcess(processes, activeWindowTitle, activeWindowPID)
		if gameProc != nil && gameName != "" {
			category := "Games"
			specificActivity := gameName
			key := mountKeyPair(category, specificActivity)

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

	// Atualiza o processo ativo atual
	if activeProcessFound {
		currentProcessKey = activeKey
	} else {
		currentProcessKey = ""
	}
}
func (at *ActivityTracker) updateOrCreateEntry(key, category, specificActivity, currentDate string, currentTime time.Time) {
	now := time.Now()

	if entry, exists := at.activities[key]; exists {
		// Atualiza entrada existente
		entry.LastCheck = &now
		at.activities[key] = entry
	} else {
		// Cria nova entrada
		entry := RoutineEntry{
			Activity:         category,
			SpecificActivity: specificActivity,
			Duration:         0,
			Date:             currentDate,
			StartTime:        currentTime,
			LastCheck:        &now,
		}

		result, err := at.db.Exec(`
			INSERT INTO routine_entries (activity, specific_activity, duration, date, start_time) 
			VALUES (?, ?, ?, ?, ?)
		`, entry.Activity, entry.SpecificActivity, entry.Duration, entry.Date, entry.StartTime.Format("2006-01-02T15:04:05Z"))

		if err != nil {
			log.Println("Error inserting entry:", err)
			return
		}

		id, err := result.LastInsertId()
		if err != nil {
			log.Println("Error getting last insert ID:", err)
			return
		}

		entry.ID = int(id)
		at.activities[key] = entry
	}
}

func monitorProcesses(db *sql.DB) {
	tracker := newActivityTracker(db)
	for {
		processes, err := process.Processes()
		if err != nil {
			log.Println("Error getting processes:", err)
			continue
		}
		tracker.updateActivities(processes)
		time.Sleep(refreshTime * time.Second)
	}
}

func getRoutineEntries(w http.ResponseWriter, r *http.Request) {
	db, err := sql.Open("sqlite3", "./routine.db")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT id, activity, specific_activity, duration, date, start_time 
		FROM routine_entries 
		WHERE date = ?
	`, time.Now().Format("2006-01-02"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	entries := []RoutineEntry{}
	for rows.Next() {
		var entry RoutineEntry
		var startTimeStr string
		err := rows.Scan(&entry.ID, &entry.Activity, &entry.SpecificActivity, &entry.Duration, &entry.Date, &startTimeStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		entry.StartTime, err = time.Parse("2006-01-02T15:04:05Z", startTimeStr)

		if err != nil {
			log.Println("Error parsing start time:", err)
			entry.StartTime = time.Time{}
		}
		entries = append(entries, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}

func (a *ActivityTracker) setupMemory() {
	db, err := sql.Open("sqlite3", "./routine.db")
	if err != nil {
		log.Panicf("an error %v", err)
		return
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT id, activity, specific_activity, duration, date, start_time 
		FROM routine_entries 
		WHERE date = ?
	`, time.Now().Format("2006-01-02"))
	if err != nil {
		log.Panicf("an error %v", err)
	}
	defer rows.Close()

	lastCheck := time.Now()
	for rows.Next() {
		var entry RoutineEntry
		var startTimeStr string
		err := rows.Scan(&entry.ID, &entry.Activity, &entry.SpecificActivity, &entry.Duration, &entry.Date, &startTimeStr)
		if err != nil {
			log.Panicf("An error %v", err)
			return
		}
		entry.StartTime, err = time.Parse("2006-01-02T15:04:05Z", startTimeStr)
		if err != nil {
			log.Println("Error parsing start time:", err)
			entry.StartTime = time.Time{}
		}
		key := mountKeyPair(entry.Activity, entry.SpecificActivity)
		entry.LastCheck = &lastCheck
		a.activities[key] = entry
	}
}

// ServeFrontend handles serving the React static files and SPA routing
func ServeFrontend(fs http.FileSystem) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if the requested path exists in the filesystem
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		f, err := fs.Open(path)
		if os.IsNotExist(err) {
			// For SPA, serve index.html for non-existent paths (client-side routing)
			f, err = fs.Open("index.html")
			if err != nil {
				http.Error(w, "Not found", http.StatusNotFound)
				return
			}
			defer f.Close()
			http.ServeFile(w, r, filepath.Join("build", "index.html"))
			return
		}
		defer f.Close()
		// Serve the requested file
		http.FileServer(fs).ServeHTTP(w, r)
	}
}

func main() {
	db, err := sql.Open("sqlite3", "./routine.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS routine_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity TEXT,
			specific_activity TEXT,
			duration INTEGER,
			date TEXT,
			start_time TEXT
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	go monitorProcesses(db)

	// Serve static files from the build directory
	fs := http.Dir("./build")
	fileServer := ServeFrontend(fs)

	// API routes
	http.HandleFunc("/routine", getRoutineEntries)

	// Serve frontend for all other routes
	http.HandleFunc("/", fileServer)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

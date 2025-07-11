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

type RoutineEntry struct {
	ID               int       `json:"id"`
	Activity         string    `json:"activity"`
	SpecificActivity string    `json:"specific_activity"`
	Duration         int       `json:"duration"`
	Date             string    `json:"date"`
	StartTime        time.Time `json:"startTime,omitempty"`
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
			gamePath := parts[1]
			gameName := strings.Split(gamePath, "/")[len(strings.Split(gamePath, "/"))-1]
			extensions := []string{".exe", ".sh", ".bin"}
			for _, ext := range extensions {
				gameName = strings.TrimSuffix(gameName, ext)
			}
			return gameName
		}
	}
	return "Unknown Game"
}

func getActiveWindowTitle() string {
	cmd := exec.Command("xdotool", "getactivewindow", "getwindowname")
	output, err := cmd.Output()
	if err != nil {
		log.Println("Error getting active window title:", err)
		return ""
	}
	return strings.TrimSpace(string(output))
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
	socialMediaSites := []string{"X", "YouTube", "Facebook", "Twitter", "Instagram"}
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

func (at *ActivityTracker) updateActivities(processes []*process.Process) {
	currentTime := time.Now()
	currentDate := currentTime.Format("2006-01-02")

	if currentTime.Sub(at.lastUpdate) < refreshTime*time.Second {
		return
	}
	at.lastUpdate = currentTime

	for _, proc := range processes {
		name, err := proc.Name()
		if err != nil {
			continue
		}

		category := categorizeProcess(name)
		specificActivity := ""
		if category == "Browser" {
			title := getActiveWindowTitle()
			if isSocialMediaSite(title) {
				category = "Social Media"
				specificActivity = getSocialMediaName(title)
			}
		} else if isGameProcess(proc.Pid) {
			category = "Games"
			cmdline, err := proc.Cmdline()
			if err == nil {
				specificActivity = getGameNameFromCmdline(cmdline)
			}
		}
		if category != "Other" {
			key := fmt.Sprintf("%s-%s", category, specificActivity)
			if entry, exists := at.activities[key]; exists {
				duration := int(currentTime.Sub(entry.StartTime).Seconds())
				_, err = at.db.Exec(`
                    UPDATE routine_entries 
                    SET duration = ?
                    WHERE id = ?
                `, duration, entry.ID)
				if err != nil {
					log.Println("Error updating duration:", err)
				}
				at.activities[key] = RoutineEntry{
					ID:               entry.ID,
					Activity:         category,
					SpecificActivity: specificActivity,
					Duration:         duration,
					Date:             currentDate,
					StartTime:        entry.StartTime,
				}
			} else {
				entry := RoutineEntry{
					Activity:         category,
					SpecificActivity: specificActivity,
					Duration:         0,
					Date:             currentDate,
					StartTime:        currentTime,
				}
				result, err := at.db.Exec(`
                    INSERT INTO routine_entries (activity, specific_activity, duration, date, start_time) VALUES (?, ?, ?, ?, ?)
                `, entry.Activity, entry.SpecificActivity, entry.Duration, entry.Date, entry.StartTime.Format("2006-01-02T15:04:05Z"))
				if err != nil {
					log.Println("Error inserting entry:", err)
					continue
				}
				id, err := result.LastInsertId()
				if err != nil {
					log.Println("Error getting last insert ID:", err)
					continue
				}
				entry.ID = int(id)
				at.activities[key] = entry
			}
		} else {
			for key, entry := range at.activities {
				if !processRunning(proc.Pid) {
					duration := int(currentTime.Sub(entry.StartTime).Seconds())
					_, err := at.db.Exec(`
                        UPDATE routine_entries 
                        SET duration = ?, start_time = ?
                        WHERE id = ?
                    `, duration, entry.StartTime.Format("2006-01-02T15:04:05Z"), entry.ID)
					if err != nil {
						log.Println("Error updating duration:", err)
					}
					delete(at.activities, key)
				}
			}
		}
	}
}

func processRunning(pid int32) bool {
	_, err := process.NewProcess(pid)
	return err == nil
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
		key := fmt.Sprintf("%s-%s", entry.Activity, entry.SpecificActivity)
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

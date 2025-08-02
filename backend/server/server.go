package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/victorhdchagas/mylife/audio"
	"github.com/victorhdchagas/mylife/handlers"
)

// Server representa o servidor HTTP
type Server struct {
	db            *sql.DB
	port          int
	PluginManager *audio.PluginManager
}

// NewServer cria uma nova instância do servidor
func NewServer(db *sql.DB, port int, pm *audio.PluginManager) *Server {
	return &Server{
		db:            db,
		port:          port,
		PluginManager: pm,
	}
}

// Start inicia o servidor HTTP
func (s *Server) Start() error {
	routineHandler := handlers.NewRoutineHandler(s.db)

	http.HandleFunc("/api/routine", routineHandler.GetRoutineEntries)
	http.HandleFunc("/api/routine/stats", routineHandler.GetRoutineStats)

	// Rota para listar plugins
	http.HandleFunc("/api/plugins/", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		// Trata a requisição preflight OPTIONS
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		switch r.Method {
		case http.MethodGet:
			plugins := s.PluginManager.GetPlugins()
			type pluginInfo struct {
				ID     int         `json:"id"`
				Name   string      `json:"name"`
				Type   string      `json:"type"`
				Config interface{} `json:"config"`
			}
			infos := make([]pluginInfo, 0, len(plugins))
			for _, p := range plugins {
				config := p.GetConfig()

				switch v := config.(type) {

				case []interface{}:
					infos = append(infos, pluginInfo{Name: p.GetName(), Config: v, Type: p.GetPluginType(), ID: p.GetID()})
				case map[string]interface{}:
					infos = append(infos, pluginInfo{Name: p.GetName(), Config: v, Type: p.GetPluginType(), ID: p.GetID()})
				default:
					infos = append(infos, pluginInfo{Name: p.GetName(), Config: v, Type: p.GetPluginType(), ID: p.GetID()})
				}
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(infos)
		case http.MethodPost:
			// Adiciona novo plugin
			var req struct {
				Type   string      `json:"type"`
				Name   string      `json:"name"`
				Config interface{} `json:"config"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			var plugin audio.Plugin
			switch req.Type {
			case "audio":
				cfg, _ := req.Config.(map[string]interface{})
				ac := audio.NewDynamicConfig(req.Name)
				if filePath, ok := cfg["file_path"].(string); ok {
					ac.Set("file_path", filePath)
				}
				if interval, ok := cfg["interval"].(float64); ok {
					ac.Set("interval", int(interval))
				}

				plugin = &audio.SimpleAudioPlugin{RefreshTime: 2}
				plugin.Configure(ac)
			case "notify":
				cfg, _ := req.Config.(map[string]interface{})
				dc := audio.NewDynamicConfig(req.Name)
				// Corrige conversão de phrases
				dc.Name = req.Name
				if phrasesRaw, ok := cfg["phrases"].([]interface{}); ok {
					phrases := make([]string, len(phrasesRaw))
					for i, v := range phrasesRaw {
						phrases[i], _ = v.(string)
					}
					dc.Set("phrases", phrases)
				}
				if interval, ok := cfg["interval"].(float64); ok {
					dc.Set("interval", int(interval))
				}
				if duration, ok := cfg["duration"].(float64); ok {
					dc.Set("duration", int(duration))
				}
				plugin = &audio.SimpleNotifyPlugin{RefreshTime: 2}
				plugin.Configure(dc)
			default:
				http.Error(w, "Unknown plugin type", http.StatusBadRequest)
				return
			}
			s.PluginManager.AddPlugin(plugin)
			if err := s.PluginManager.SaveToDatabase(); err != nil {
				http.Error(w, fmt.Sprintf("Error saving plugin: %v", err), http.StatusInternalServerError)
				return
			}
			log.Printf("Plugin %s added successfully", req.Name)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Plugin added successfully"})
		case http.MethodDelete:
			parts := strings.Split(r.URL.Path, "/")
			if len(parts) != 4 || parts[3] == "" {
				http.Error(w, "Invalid URL", http.StatusBadRequest)
				return
			}
			idStr := parts[3] // O ID é a última parte da URL
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid ID", http.StatusBadRequest)
				return
			}

			err = s.PluginManager.DeletePlugin(id)
			if err != nil {
				http.Error(w, "Plugin not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"message": fmt.Sprintf("Plugin with ID %d deleted successfully", id)})
		case http.MethodPut:
			parts := strings.Split(r.URL.Path, "/")
			if len(parts) != 4 || parts[3] == "" {
				http.Error(w, "Invalid URL", http.StatusBadRequest)
				return
			}
			idStr := parts[3] // O ID é a última parte da URL
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid ID", http.StatusBadRequest)
				return
			}

			// Adiciona novo plugin
			var req struct {
				Type   string      `json:"type"`
				Name   string      `json:"name"`
				Config interface{} `json:"config"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			var plugin audio.Plugin
			switch req.Type {
			case "audioplugin":
				cfg, _ := req.Config.(map[string]interface{})
				ac := audio.NewDynamicConfig(req.Name)
				if filePath, ok := cfg["file_path"].(string); ok {
					ac.Set("file_path", filePath)
				}
				if interval, ok := cfg["interval"].(float64); ok {
					ac.Set("interval", int(interval))
				}

				plugin = &audio.SimpleAudioPlugin{RefreshTime: 2}
				plugin.Configure(ac)
			case "notifyplugin":
				cfg, _ := req.Config.(map[string]interface{})
				dc := audio.NewDynamicConfig(req.Name)
				// Corrige conversão de phrases
				dc.Name = req.Name
				if phrasesRaw, ok := cfg["phrases"].([]interface{}); ok {
					phrases := make([]string, len(phrasesRaw))
					for i, v := range phrasesRaw {
						phrases[i], _ = v.(string)
					}
					dc.Set("phrases", phrases)
				}
				if interval, ok := cfg["interval"].(float64); ok {
					dc.Set("interval", int(interval))
				}
				if duration, ok := cfg["duration"].(float64); ok {
					dc.Set("duration", int(duration))
				}
				plugin = &audio.SimpleNotifyPlugin{RefreshTime: 2}
				plugin.Configure(dc)
			default:
				http.Error(w, "Unknown plugin type", http.StatusBadRequest)
				return
			}
			plugin.SetID(id) // Define o ID do plugin
			if err := s.PluginManager.UpdatePlugin(id, plugin); err != nil {
				log.Printf("Error deleting plugin with ID %d: %v", id, err)
				http.Error(w, "Plugin not found", http.StatusNotFound)
				return
			}

			log.Printf("Plugin %s added successfully", req.Name)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "success", "message": "Plugin added successfully"})
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Rota para alterar config de plugin
	http.HandleFunc("/api/plugins/update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Name   string      `json:"name"`
			Config interface{} `json:"config"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		ok := s.PluginManager.UpdatePluginConfig(req.Name, req.Config)
		if !ok {
			http.Error(w, "Plugin not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	staticDir := "./build"
	fs := http.FileServer(http.Dir(staticDir))
	http.Handle("/", http.StripPrefix("/", fs))

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Printf("Serving static files from: %s", staticDir)
	log.Printf("API endpoints available at: /api/routine, /api/routine/stats, /api/plugins, /api/plugins/update")

	return http.ListenAndServe(addr, nil)
}

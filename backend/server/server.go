package server

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/victorhdchagas/mylife/handlers"
)

// Server representa o servidor HTTP
type Server struct {
	db   *sql.DB
	port int
}

// NewServer cria uma nova instância do servidor
func NewServer(db *sql.DB, port int) *Server {
	return &Server{
		db:   db,
		port: port,
	}
}

// Start inicia o servidor HTTP
func (s *Server) Start() error {
	// Cria o handler de rotinas
	routineHandler := handlers.NewRoutineHandler(s.db)

	// Configura rotas da API
	http.HandleFunc("/api/routine", routineHandler.GetRoutineEntries)
	http.HandleFunc("/api/routine/stats", routineHandler.GetRoutineStats)

	// Serve arquivos estáticos
	staticDir := "./build"
	fs := http.FileServer(http.Dir(staticDir))
	http.Handle("/", http.StripPrefix("/", fs))

	// Middleware para log de requisições
	http.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("API Request: %s %s", r.Method, r.URL.Path)

		// Roteamento manual para as APIs
		switch r.URL.Path {
		case "/api/routine":
			routineHandler.GetRoutineEntries(w, r)
		case "/api/routine/stats":
			routineHandler.GetRoutineStats(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Printf("Serving static files from: %s", staticDir)
	log.Printf("API endpoints available at: /api/routine and /api/routine/stats")

	return http.ListenAndServe(addr, nil)
}

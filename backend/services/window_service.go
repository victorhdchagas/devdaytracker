package services

import (
	"strings"
)

// WindowService gerencia operações relacionadas a janelas
type WindowService struct{}

// NewWindowService cria uma nova instância do WindowService
func NewWindowService() *WindowService {
	return &WindowService{}
}

// GetActiveWindowInfo retorna informações da janela ativa
func (ws *WindowService) GetActiveWindowInfo() (title string, pid int32, err error) {
	// Esta função deve ser implementada de acordo com o SO
	// Aqui está um placeholder - você precisa implementar para seu SO específico
	return getActiveWindowTitle() // Função original que você já tem
}

// IsKnownNonGameWindow verifica se a janela é de um aplicativo conhecido que não é jogo
func (ws *WindowService) IsKnownNonGameWindow(title string) bool {
	nonGameApps := []string{
		"visual studio", "firefox", "chrome", "chromium",
		"terminal", "code", "claude", "github", "stackoverflow", "google",
	}

	titleLower := strings.ToLower(title)
	for _, app := range nonGameApps {
		if strings.Contains(titleLower, app) {
			return true
		}
	}
	return false
}

// IsPotentialGameWindow verifica se a janela pode ser de um jogo
func (ws *WindowService) IsPotentialGameWindow(title string) bool {
	if len(title) <= 3 {
		return false
	}

	// Verifica se contém indicadores de não ser um jogo
	nonGameIndicators := []string{
		"http", ".com", ".org", " - ", // Evita títulos de browsers
	}

	for _, indicator := range nonGameIndicators {
		if strings.Contains(title, indicator) {
			return false
		}
	}

	return true
}

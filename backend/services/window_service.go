package services

import (
	"os/exec"
	"strconv"
	"strings"
)

// WindowService gerencia operações relacionadas a janelas no Linux
type WindowService struct{}

// NewWindowService cria uma nova instância do WindowService
func NewWindowService() *WindowService {
	return &WindowService{}
}

// GetActiveWindowInfo retorna informações da janela ativa (implementação para Linux/X11)
func (ws *WindowService) GetActiveWindowInfo() (title string, pid int32, err error) {
	// Implementação usando xprop e xdotool para Linux
	return ws.getActiveWindowTitle()
}

// getActiveWindowTitle obtém o título e PID da janela ativa (função original adaptada)
func (ws *WindowService) getActiveWindowTitle() (string, int32, error) {
	// Obter ID da janela ativa
	cmd := exec.Command("xdotool", "getactivewindow")
	output, err := cmd.Output()
	if err != nil {
		return "", 0, err
	}

	windowID := strings.TrimSpace(string(output))

	// Obter título da janela
	cmd = exec.Command("xdotool", "getwindowname", windowID)
	titleOutput, err := cmd.Output()
	if err != nil {
		return "", 0, err
	}
	title := strings.TrimSpace(string(titleOutput))

	// Obter PID da janela
	cmd = exec.Command("xprop", "-id", windowID, "_NET_WM_PID")
	pidOutput, err := cmd.Output()
	if err != nil {
		return title, 0, err
	}

	pidStr := strings.TrimSpace(string(pidOutput))
	if strings.Contains(pidStr, "=") {
		parts := strings.Split(pidStr, "=")
		if len(parts) > 1 {
			pidStr = strings.TrimSpace(parts[1])
		}
	}

	pid, err := strconv.ParseInt(pidStr, 10, 32)
	if err != nil {
		return title, 0, err
	}

	return title, int32(pid), nil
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

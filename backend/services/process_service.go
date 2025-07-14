// services/process_service.go
package services

import (
	"strings"

	"github.com/shirou/gopsutil/process"
)

// ProcessService gerencia operações relacionadas a processos
type ProcessService struct{}

// NewProcessService cria uma nova instância do ProcessService
func NewProcessService() *ProcessService {
	return &ProcessService{}
}

// CategorizeProcess categoriza um processo baseado no nome
func (ps *ProcessService) CategorizeProcess(name string) string {
	return ps.categorizeProcess(name)
}

// categorizeProcess implementa a categorização original
func (ps *ProcessService) categorizeProcess(name string) string {
	name = strings.ToLower(name)

	// Browsers
	browsers := []string{"firefox", "chrome", "chromium", "opera", "safari", "edge", "brave"}
	for _, browser := range browsers {
		if strings.Contains(name, browser) {
			return "Browser"
		}
	}

	// Editores e IDEs
	editors := []string{"code", "vim", "emacs", "nano", "atom", "sublime", "intellij", "eclipse", "vscode"}
	for _, editor := range editors {
		if strings.Contains(name, editor) {
			return "Working"
		}
	}

	// Ferramentas de desenvolvimento
	devTools := []string{"git", "docker", "kubectl", "terraform", "ansible"}
	for _, tool := range devTools {
		if strings.Contains(name, tool) {
			return "Working"
		}
	}

	// Jogos Steam
	if strings.Contains(name, "steam") || ps.IsGameProcess(0) { // 0 é placeholder, será passado o PID real
		return "Games"
	}

	// Comunicação
	communication := []string{"discord", "slack", "telegram", "whatsapp", "signal", "teams"}
	for _, comm := range communication {
		if strings.Contains(name, comm) {
			return "Communication"
		}
	}

	// Mídia
	media := []string{"vlc", "spotify", "youtube", "netflix", "media", "player"}
	for _, med := range media {
		if strings.Contains(name, med) {
			return "Entertainment"
		}
	}

	return "Other"
}

// IsGameProcess verifica se um processo é um jogo Steam
func (ps *ProcessService) IsGameProcess(pid int32) bool {
	return ps.isGameProcess(pid)
}

// isGameProcess implementa a verificação original
func (ps *ProcessService) isGameProcess(pid int32) bool {
	if pid == 0 {
		return false
	}

	proc, err := process.NewProcess(pid)
	if err != nil {
		return false
	}

	// Verifica se é um processo Steam
	cmdline, err := proc.Cmdline()
	if err != nil {
		return false
	}

	// Verifica se contém indicadores de processo Steam
	steamIndicators := []string{
		"SteamLaunch",
		"steam.exe",
		"steamapps",
		"Steam/steamapps",
	}

	for _, indicator := range steamIndicators {
		if strings.Contains(cmdline, indicator) {
			return true
		}
	}

	// Verifica se o processo pai é Steam
	ppid, err := proc.Ppid()
	if err != nil {
		return false
	}

	parentProc, err := process.NewProcess(ppid)
	if err != nil {
		return false
	}

	parentName, err := parentProc.Name()
	if err != nil {
		return false
	}

	return strings.Contains(strings.ToLower(parentName), "steam")
}

// IsSocialMediaSite verifica se o título da janela é de uma rede social
func (ps *ProcessService) IsSocialMediaSite(title string) bool {
	return ps.isSocialMediaSite(title)
}

// isSocialMediaSite implementa a verificação original
func (ps *ProcessService) isSocialMediaSite(title string) bool {
	socialSites := []string{
		"facebook", "twitter", "instagram", "linkedin", "tiktok",
		"youtube", "reddit", "discord", "whatsapp", "telegram",
		"snapchat", "pinterest", "tumblr", "twitch", "/ x", "x:",
	}

	titleLower := strings.ToLower(title)
	for _, site := range socialSites {
		if strings.Contains(titleLower, site) {
			return true
		}
	}
	return false
}

// GetSocialMediaName extrai o nome da rede social do título
func (ps *ProcessService) GetSocialMediaName(title string) string {
	return ps.getSocialMediaName(title)
}

// getSocialMediaName implementa a extração original
func (ps *ProcessService) getSocialMediaName(title string) string {
	titleLower := strings.ToLower(title)

	socialSites := map[string]string{
		"facebook":  "Facebook",
		"twitter":   "Twitter",
		"instagram": "Instagram",
		"linkedin":  "LinkedIn",
		"tiktok":    "TikTok",
		"youtube":   "YouTube",
		"reddit":    "Reddit",
		"discord":   "Discord",
		"whatsapp":  "WhatsApp",
		"telegram":  "Telegram",
		"snapchat":  "Snapchat",
		"pinterest": "Pinterest",
		"tumblr":    "Tumblr",
		"twitch":    "Twitch",
		"/ x":       "X",
		"x:":        "X",
	}

	for key, value := range socialSites {
		if strings.Contains(titleLower, key) {
			return value
		}
	}

	return "Social Media"
}

package services

import (
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/process"
)

// GameDetector detecta jogos Steam
type GameDetector struct {
	processService *ProcessService
	windowService  *WindowService
}

// NewGameDetector cria uma nova instância do GameDetector
func NewGameDetector(processService *ProcessService, windowService *WindowService) *GameDetector {
	return &GameDetector{
		processService: processService,
		windowService:  windowService,
	}
}

// FindMainGameProcess encontra o processo principal do jogo Steam (função original)
func (gd *GameDetector) FindMainGameProcess(processes []*process.Process, activeWindowTitle string, activeWindowPID int32) (*process.Process, string) {
	var steamLaunchProc *process.Process
	var gameName string

	// Primeiro verifica se a janela ativa é realmente um jogo
	if gd.windowService.IsKnownNonGameWindow(activeWindowTitle) {
		return nil, ""
	}

	// Verifica se existe um processo Steam relacionado E se a janela ativa pode ser um jogo
	for _, proc := range processes {
		if gd.processService.IsGameProcess(proc.Pid) {
			steamLaunchProc = proc

			// Tenta obter o nome do jogo da linha de comando
			cmdline, err := proc.Cmdline()
			if err == nil {
				extractedName := gd.getGameNameFromCmdline(cmdline)
				if extractedName != "Unknown Game" && extractedName != "" {
					gameName = extractedName
					break
				}
			}

			// Se não conseguiu extrair da linha de comando, tenta usar o título da janela
			if gameName == "" && gd.windowService.IsPotentialGameWindow(activeWindowTitle) {
				gameName = strings.TrimSpace(activeWindowTitle)
			}
		}
	}

	// Só retorna se conseguiu identificar um nome de jogo válido
	if steamLaunchProc != nil && gameName != "" {
		// Verifica se o processo Steam está relacionado com a janela ativa
		isGameActive := steamLaunchProc.Pid == activeWindowPID ||
			strings.Contains(strings.ToLower(activeWindowTitle), strings.ToLower(gameName))

		if isGameActive {
			return steamLaunchProc, gameName
		}
	}

	return nil, ""
}

// getGameNameFromCmdline extrai o nome do jogo da linha de comando (função original)
func (gd *GameDetector) getGameNameFromCmdline(cmdline string) string {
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
					if gd.isNumeric(gameName) {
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

// isNumeric verifica se a string contém apenas números
func (gd *GameDetector) isNumeric(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

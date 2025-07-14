package utils

import (
	"strconv"
	"strings"
)

// IsNumeric verifica se a string contém apenas números
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

// ContainsAny verifica se a string contém qualquer uma das substrings
func ContainsAny(s string, substrings []string) bool {
	sLower := strings.ToLower(s)
	for _, sub := range substrings {
		if strings.Contains(sLower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

// CleanGameName limpa o nome do jogo removendo extensões e caracteres inválidos
func CleanGameName(name string) string {
	// Remove extensões comuns
	extensions := []string{".exe", ".sh", ".bin", ".vdf", ".app"}
	for _, ext := range extensions {
		name = strings.TrimSuffix(name, ext)
	}

	// Remove espaços extras
	name = strings.TrimSpace(name)

	return name
}

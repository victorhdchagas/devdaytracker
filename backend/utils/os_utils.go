package utils

import (
	"runtime"
)

// GetOS retorna o sistema operacional atual
func GetOS() string {
	return runtime.GOOS
}

// IsWindows verifica se está rodando no Windows
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// IsLinux verifica se está rodando no Linux
func IsLinux() bool {
	return runtime.GOOS == "linux"
}

// IsMacOS verifica se está rodando no macOS
func IsMacOS() bool {
	return runtime.GOOS == "darwin"
}

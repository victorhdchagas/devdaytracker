package services

// ProcessService gerencia operações relacionadas a processos
type ProcessService struct{}

// NewProcessService cria uma nova instância do ProcessService
func NewProcessService() *ProcessService {
	return &ProcessService{}
}

// CategorizeProcess categoriza um processo baseado no nome
func (ps *ProcessService) CategorizeProcess(name string) string {
	// Esta função deve ser implementada baseada na função original categorizeProcess
	return categorizeProcess(name) // Função original que você já tem
}

// IsGameProcess verifica se um processo é um jogo
func (ps *ProcessService) IsGameProcess(pid int32) bool {
	// Esta função deve ser implementada baseada na função original isGameProcess
	return isGameProcess(pid) // Função original que você já tem
}

// IsSocialMediaSite verifica se o título da janela é de uma rede social
func (ps *ProcessService) IsSocialMediaSite(title string) bool {
	// Esta função deve ser implementada baseada na função original isSocialMediaSite
	return isSocialMediaSite(title) // Função original que você já tem
}

// GetSocialMediaName extrai o nome da rede social do título
func (ps *ProcessService) GetSocialMediaName(title string) string {
	// Esta função deve ser implementada baseada na função original getSocialMediaName
	return getSocialMediaName(title) // Função original que você já tem
}

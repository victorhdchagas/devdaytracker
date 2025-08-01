package audio

import (
	"encoding/json"
	"sync"
)

type DynamicConfig struct {
	mu     sync.RWMutex
	values map[string]interface{}
	Name   string
}

func NewDynamicConfig(name string) *DynamicConfig {
	return &DynamicConfig{values: make(map[string]interface{}), Name: name}
}

func (c *DynamicConfig) SetValuesFromJSON(config string) {
	// Implementar a lógica para definir os valores a partir de uma string JSON
	// Isso pode envolver deserialização de JSON para o mapa values

	c.mu.Lock()
	defer c.mu.Unlock()
	c.values = make(map[string]interface{})
	// Exemplo de implementação simples (substitua com lógica real)
	json.Unmarshal([]byte(config), &c.values)

}

func (c *DynamicConfig) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.values[key]
}

func (c *DynamicConfig) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[key] = value
}

func (c *DynamicConfig) GetValues() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Retorna uma cópia para evitar que o mapa interno seja modificado fora da struct.
	// É mais seguro, mas para o seu caso, retornar o mapa diretamente também funcionaria.
	// Para retornar o mapa diretamente: `return c.values`

	// Versão segura:
	copyMap := make(map[string]interface{})
	for k, v := range c.values {
		copyMap[k] = v
	}
	return copyMap
}

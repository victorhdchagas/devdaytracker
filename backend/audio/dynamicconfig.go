package audio

import (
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

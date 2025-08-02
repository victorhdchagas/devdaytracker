package audio

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/victorhdchagas/mylife/models"
)

// Plugin interface está definida em structs.go

type PluginManager struct {
	mu      sync.RWMutex
	plugins []Plugin
	db      *sql.DB
}

func NewPluginManager(db *sql.DB) *PluginManager {
	return &PluginManager{plugins: make([]Plugin, 0), db: db}
}

func (pm *PluginManager) AddPlugin(plugin Plugin) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	pm.plugins = append(pm.plugins, plugin)
}

// UpdatePlugin atualiza um plugin existente em memória e no banco de dados.
func (pm *PluginManager) UpdatePlugin(id int, newPlugin Plugin) error {
	pm.mu.Lock()

	var foundIndex = -1
	for i, p := range pm.plugins {
		if p.GetID() == id {
			foundIndex = i
			break
		}
	}

	if foundIndex == -1 {
		return fmt.Errorf("plugin with ID %d not found", id)
	}

	// Configura o ID do novo plugin para garantir que a atualização funcione corretamente
	newPlugin.SetID(id)

	// Substitui o plugin antigo pelo novo na lista in-memory
	pm.plugins[foundIndex] = newPlugin

	// Salva a alteração no banco de dados. A função SaveToDatabase já
	// sabe como fazer um UPDATE para um plugin com ID > 0.

	pm.mu.Unlock()
	if err := pm.SaveToDatabase(); err != nil {
		return fmt.Errorf("failed to save updated plugin to database: %w", err)
	}

	// A função LoadDatabase é chamada dentro de SaveToDatabase para recarregar os dados
	// do banco, garantindo que os dados in-memory e do banco estejam sincronizados.
	return nil
}

func (pm *PluginManager) LoadDatabase() error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	rows, err := pm.db.Query("SELECT id, name, config, kind FROM config_plugins")
	if err != nil {

		return fmt.Errorf("error loading plugins from database: %w", err)
	}
	defer rows.Close()
	var count int
	pm.plugins = make([]Plugin, 0)
	for rows.Next() {
		count++
		var id int
		var name string
		var config string
		var pluginType string

		if err := rows.Scan(&id, &name, &config, &pluginType); err != nil {
			log.Printf("Error scanning plugin row: %v", err)
			panic(fmt.Sprintf("Error scanning plugin row: %v", err))
		}

		var plugin Plugin
		switch pluginType {
		case "audioplugin":
			plugin = &SimpleAudioPlugin{RefreshTime: 2}
		case "notifyplugin":
			plugin = &SimpleNotifyPlugin{RefreshTime: 2}
		default:
			continue
		}

		log.Printf("Loaded plugin: %s (ID: %d, Type: %s)", name, id, pluginType)
		dc := NewDynamicConfig(name)
		plugin.SetID(id)
		plugin.SetConfig(dc)
		dc.SetValuesFromJSON(config)
		plugin.Configure(dc)

		pm.plugins = append(pm.plugins, plugin)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating over plugin rows: %w", err)
	}
	log.Printf("Loaded %d plugins from database (%d iterations)", len(pm.plugins), count)
	return nil
}

func (pm *PluginManager) DeletePlugin(id int) error {
	pm.mu.Lock()

	tx, err := pm.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("DELETE FROM config_plugins WHERE id = ?")
	if err != nil {
		return fmt.Errorf("failed to prepare delete statement: %w", err)
	}
	defer stmt.Close()

	if _, err := stmt.Exec(id); err != nil {
		return fmt.Errorf("failed to execute delete statement: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	pm.mu.Unlock()
	pm.LoadDatabase()
	return nil
}

func (pm *PluginManager) SaveToDatabase() error {
	pm.mu.Lock()

	tx, err := pm.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Prepara a query de INSERT e UPDATE
	insertStmt, err := tx.Prepare("INSERT INTO config_plugins (name, config, kind) VALUES (?, ?, ?)")
	if err != nil {
		return fmt.Errorf("failed to prepare insert statement: %w", err)
	}
	defer insertStmt.Close()

	updateStmt, err := tx.Prepare("UPDATE config_plugins SET name = ?, config = ?, kind = ? WHERE id = ?")
	if err != nil {
		return fmt.Errorf("failed to prepare update statement: %w", err)
	}
	defer updateStmt.Close()

	for _, plugin := range pm.plugins {
		configJSON, ok := plugin.GetConfig().(map[string]interface{})
		if !ok {
			continue
		}

		configStr, err := json.Marshal(configJSON)
		if err != nil {
			return fmt.Errorf("failed to marshal config to JSON: %w", err)
		}

		// Se o ID for 0, é um novo plugin, então insere
		if plugin.GetID() == 0 {
			if _, err := insertStmt.Exec(plugin.GetName(), string(configStr), plugin.GetPluginType()); err != nil {
				return fmt.Errorf("failed to insert new plugin: %w", err)
			}
		} else {
			// Se o ID for diferente de 0, o plugin já existe e precisa ser atualizado
			log.Printf("Updating plugin: %s (ID: %d)", plugin.GetName(), plugin.GetID())
			if _, err := updateStmt.Exec(plugin.GetName(), string(configStr), plugin.GetPluginType(), plugin.GetID()); err != nil {
				return fmt.Errorf("failed to update existing plugin: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	pm.mu.Unlock()
	pm.LoadDatabase()
	return nil
}
func (pm *PluginManager) GetPlugins() []Plugin {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	return pm.plugins
}

func (pm *PluginManager) GetPlugin(name string) (Plugin, bool) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	var toReturn Plugin
	for _, p := range pm.plugins {
		if name == p.GetName() {
			return p, true
		}
	}
	return toReturn, false
}

func (pm *PluginManager) UpdatePluginConfig(name string, config interface{}) bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	p, ok := pm.GetPlugin(name)
	if !ok {
		return false
	}
	p.SetConfig(config)
	return true
}

func (pm *PluginManager) ExecuteAll(activity models.Activity) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	for _, plugin := range pm.plugins {
		plugin.Execute(activity)
	}
}

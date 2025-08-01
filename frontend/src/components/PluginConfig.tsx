import React, { useEffect, useState } from 'react'
import {
  fetchPlugins,
  addPlugin,
  updatePlugin,
} from '../services/pluginService'
import { Plugin } from '../types'

const PluginConfig: React.FC = () => {
  const [plugins, setPlugins] = useState<Plugin[]>([])
  const [newPlugin, setNewPlugin] = useState<string>('')
  const [editingPluginId, setEditingPluginId] = useState<number | null>(null)
  const [editingPluginName, setEditingPluginName] = useState<string>('')

  useEffect(() => {
    const loadPlugins = async () => {
      const fetchedPlugins = await fetchPlugins()
      setPlugins(fetchedPlugins)
    }

    loadPlugins()
  }, [])

  const handleAddPlugin = async () => {
    if (newPlugin) {
      await addPlugin({
        name: newPlugin,
        configuration: {},
        enabled: true,
        version: '1.0',
        id: Date.now(),
      })
      setNewPlugin('')
      const fetchedPlugins = await fetchPlugins()
      setPlugins(fetchedPlugins)
    }
  }

  const handleEditPlugin = async (id: number) => {
    if (editingPluginName) {
      const pluginToUpdate = plugins.find((p) => p.id === id)
      if (!pluginToUpdate) return
      await updatePlugin(pluginToUpdate)
      setEditingPluginId(null)
      setEditingPluginName('')
      const fetchedPlugins = await fetchPlugins()
      setPlugins(fetchedPlugins)
    }
  }

  return (
    <div>
      <h1>Plugin Configurations</h1>
      <div>
        <input
          type="text"
          value={newPlugin}
          onChange={(e) => setNewPlugin(e.target.value)}
          placeholder="Add new plugin"
        />
        <button onClick={handleAddPlugin}>Add Plugin</button>
      </div>
      <ul>
        {plugins.map((plugin) => (
          <li key={plugin.id}>
            {editingPluginId === plugin.id ? (
              <>
                <input
                  type="text"
                  value={editingPluginName}
                  onChange={(e) => setEditingPluginName(e.target.value)}
                />
                <button onClick={() => handleEditPlugin(plugin.id)}>
                  Save
                </button>
              </>
            ) : (
              <>
                {plugin.name}
                <button
                  onClick={() => {
                    setEditingPluginId(plugin.id)
                    setEditingPluginName(plugin.name)
                  }}
                >
                  Edit
                </button>
              </>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}

export default PluginConfig

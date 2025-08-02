import React, { useEffect, useState } from 'react'
import {
  fetchPlugins,
  addPlugin,
  updatePlugin,
  deletePlugin,
} from '../services/pluginService'
import { Plugin } from '../types'
import PluginCard from './PluginCard'

const PluginConfig: React.FC = () => {
  const [plugins, setPlugins] = useState<Plugin[]>([])
  const [editingPluginId, setEditingPluginId] = useState<number | null>(null)
  const [editingPluginName, setEditingPluginName] = useState<string>('')

  const loadPlugins = async () => {
    const fetchedPlugins = await fetchPlugins()
    setPlugins(fetchedPlugins)
  }

  useEffect(() => {
    loadPlugins()
  }, [])

  const handleAddPlugin = async () => {
    setPlugins((prev) => [
      ...prev,
      { id: Date.now(), name: 'Novo', config: {} },
    ])
    // if (newPlugin) {
    //   await addPlugin({
    //     name: newPlugin,
    //     config: {},
    //     id: Date.now(),
    //   })
    //   setNewPlugin('')
    //   const fetchedPlugins = await fetchPlugins()
    //   setPlugins(fetchedPlugins)
    // }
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
    <details className="dashboard">
      <summary>
        Plugin Configurations{' '}
        <button onClick={handleAddPlugin}>Add Plugin</button>
      </summary>

      <ul>
        <div className="plugins-container">
          {plugins.map((plugin, idx) => (
            <PluginCard
              key={idx}
              plugin={plugin}
              newplugin={plugin.name === 'Novo'}
              onCreate={async (newPlugin) => {
                setPlugins((prev) => [...prev, newPlugin])
                await addPlugin(newPlugin)

                await loadPlugins()
              }}
              onDelete={async (id) => {
                await deletePlugin(id)
                await loadPlugins()
              }}
              onUpdate={async (updatedPlugin) => {
                await updatePlugin(updatedPlugin)
                setPlugins((prev) =>
                  prev.map((p) =>
                    p.id === updatedPlugin.id ? updatedPlugin : p,
                  ),
                )
              }}
            />
          ))}
        </div>
        {/* {plugins.map((plugin) => (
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
        ))} */}
      </ul>
    </details>
  )
}

export default PluginConfig

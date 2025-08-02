import React from 'react'
import { Plugin } from '../types'

export default function PluginCard({
  plugin,
  newplugin = false,
  onCreate,
  onDelete,
  onUpdate,
}: {
  plugin: Plugin
  newplugin?: boolean
  onCreate?: (p: Plugin) => void
  onDelete?: (id: number) => void
  onUpdate?: (p: Plugin) => void
}) {
  const isEditable = newplugin || onUpdate
  return (
    <form
      className="plugin-card"
      onSubmit={(e) => {
        e.preventDefault()
        const formData = new FormData(e.currentTarget)
        try {
          JSON.parse(formData.get('config') as string)
        } catch (error) {
          alert('Invalid JSON in config field')
          return
        }
        if (newplugin) {
          const myNewPlugin: Plugin = {
            name: formData.get('plugin') as string,
            config: JSON.parse(formData.get('config') as string),
            id: 0, // ID will be set by the backend
            type: formData.get('type') as string,
          }
          e.currentTarget.reset()

          if (onCreate) onCreate(myNewPlugin)
        } else {
          const formData = new FormData(e.currentTarget)
          const updatedPlugin: Plugin = {
            ...plugin,
            name: formData.get('plugin') as string,
            config: JSON.parse(formData.get('config') as string),
            type: formData.get('type') as string,
          }
          e.currentTarget.reset()

          if (onUpdate) onUpdate(updatedPlugin)
        }
      }}
    >
      <h2>
        {isEditable && (
          <input
            type="text"
            placeholder="Plugin Name"
            name="plugin"
            defaultValue={plugin.name}
          />
        )}
        {!isEditable && <span>{plugin.name}</span>}{' '}
      </h2>
      {plugin.type && !isEditable && <i>{plugin.type}</i>}
      {isEditable && (
        <select name="type" defaultValue={plugin.type}>
          <option value="audioplugin">Audio</option>
          <option value="notifyplugin">Notify</option>
        </select>
      )}
      <textarea
        name="config"
        defaultValue={JSON.stringify(plugin.config, null, 2)}
      />
      <div className="plugin-actions">
        {newplugin && <button className="btn btn-primary">Publicar</button>}
        {newplugin && <button className="btn btn-danger">Cancelar</button>}
        {!newplugin && <button className="btn btn-primary">Update</button>}
        {!newplugin && (
          <button
            className="btn btn-danger"
            onClick={() => {
              if (onDelete && plugin.id) onDelete(plugin.id)
            }}
          >
            Delete
          </button>
        )}
      </div>
    </form>
  )
}

import React from 'react'
import { Plugin } from '../types'

export default function PluginCard({
  plugin,
  newplugin = false,
  onCreate,
}: {
  plugin: Plugin
  newplugin?: boolean
  onCreate?: (p: Plugin) => void
}) {
  return (
    <form
      className="plugin-card"
      onSubmit={(e) => {
        e.preventDefault()
        if (newplugin) {
          const formData = new FormData(e.currentTarget)
          const myNewPlugin: Plugin = {
            name: formData.get('plugin') as string,
            config: JSON.parse(formData.get('config') as string),
            id: 0, // ID will be set by the backend
            type: formData.get('type') as string,
          }
          e.currentTarget.reset()

          if (onCreate) onCreate(myNewPlugin)
        }
      }}
    >
      <h2>
        {newplugin && (
          <input type="text" placeholder="Plugin Name" name="plugin" />
        )}
        {!newplugin && <span>{plugin.name}</span>}{' '}
      </h2>
      {plugin.type && !newplugin && <i>{plugin.type}</i>}
      {newplugin && (
        <select name="type">
          <option value="audio">Audio</option>
          <option value="notify">Notify</option>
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
        {!newplugin && <button className="btn btn-danger">Delete</button>}
      </div>
    </form>
  )
}

import React from 'react'
import Dashboard from './components/Dashboard'
import './App.css'
import PluginConfig from './components/PluginConfig'
import PluginCard from './components/PluginCard'

function App() {
  return (
    <div className="App">
      <PluginConfig />
      <Dashboard />
    </div>
  )
}

export default App

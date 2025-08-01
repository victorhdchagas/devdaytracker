import axios from 'axios'
import { Plugin } from '../types'

const API_URL = 'http://localhost:8080/api/plugins'

export const fetchPlugins = async (): Promise<Plugin[]> => {
  try {
    const response = await axios.get(API_URL)
    return response.data
  } catch (error) {
    console.error('Error fetching plugins:', error)
    return []
  }
}

export const addPlugin = async (plugin: Plugin): Promise<Plugin | null> => {
  try {
    const response = await axios.post(API_URL, plugin)
    return response.data
  } catch (error) {
    console.error('Error adding plugin:', error)
    return null
  }
}

export const updatePlugin = async (plugin: Plugin): Promise<Plugin | null> => {
  try {
    const response = await axios.put(`${API_URL}/${plugin.id}`, plugin)
    return response.data
  } catch (error) {
    console.error('Error updating plugin:', error)
    return null
  }
}

export const deletePlugin = async (pluginId: number): Promise<boolean> => {
  try {
    await axios.delete(`${API_URL}/${pluginId}`)
    return true
  } catch (error) {
    console.error('Error deleting plugin:', error)
    return false
  }
}

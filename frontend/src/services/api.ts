import axios from 'axios'
import { RoutineEntry } from '../types'

const API_URL = 'http://localhost:8080/api'

export const fetchRoutineEntries = async (): Promise<RoutineEntry[]> => {
  try {
    const response = await axios.get(`${API_URL}/routine`)
    return response.data
  } catch (error) {
    console.error('Error fetching routine entries:', error)
    return []
  }
}

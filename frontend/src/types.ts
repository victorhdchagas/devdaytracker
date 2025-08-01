export interface RoutineEntry {
  id: number
  activity: string
  specificActivity: string
  duration: number
  date: string
  startTime: string
}

export interface ActivitySummary {
  activity: string
  totalDuration: number
  specificActivities: {
    name: string
    duration: number
  }[]
}

export interface Plugin {
  id: number
  name: string
  version: string
  enabled: boolean
  configuration: Record<string, any>
}

export interface PluginConfig {
  plugins: Plugin[]
}

export interface UpdatePluginConfig {
  id: number
  enabled: boolean
  configuration: Record<string, any>
}

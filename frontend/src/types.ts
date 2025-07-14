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

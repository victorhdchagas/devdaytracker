export interface RoutineEntry {
  id: number
  activity: string
  specific_activity: string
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

import { RoutineEntry, ActivitySummary } from '../types'

export const processActivityData = (
  entries: RoutineEntry[],
): {
  activitySummary: ActivitySummary[]
  totalDuration: number
} => {
  const summaryMap = new Map<string, ActivitySummary>()
  let totalDuration = 0

  entries.forEach((entry) => {
    totalDuration += entry.duration

    if (!summaryMap.has(entry.activity)) {
      summaryMap.set(entry.activity, {
        activity: entry.activity,
        totalDuration: 0,
        specificActivities: [],
      })
    }

    const summary = summaryMap.get(entry.activity)!
    summary.totalDuration += entry.duration

    const specificActivity = summary.specificActivities.find(
      (sa) => sa.name === entry.specific_activity,
    )

    if (specificActivity) {
      specificActivity.duration += entry.duration
    } else {
      summary.specificActivities.push({
        name: entry.specific_activity || 'Unknown',
        duration: entry.duration,
      })
    }
  })

  return {
    activitySummary: Array.from(summaryMap.values()),
    totalDuration,
  }
}

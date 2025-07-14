import { RoutineEntry, ActivitySummary } from '../types'

export const processActivityData = (
  entries: RoutineEntry[],
): {
  activitySummary: ActivitySummary[]
  totalDuration: number
} => {
  const summaryMap = new Map<string, ActivitySummary>()
  let totalDuration = 0

  entries
    .filter((e) => e.duration > 60)
    .forEach((entry) => {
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
        (sa) => sa.name === entry.specificActivity,
      )

      if (specificActivity) {
        specificActivity.duration += entry.duration
      } else {
        summary.specificActivities.push({
          name: entry.specificActivity || 'Unknown',
          duration: entry.duration,
        })
      }
    })

  return {
    activitySummary: Array.from(summaryMap.values()),
    totalDuration,
  }
}

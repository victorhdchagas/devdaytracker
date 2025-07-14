import React, { useEffect, useState, useCallback } from 'react'
import { Bar, Pie } from 'react-chartjs-2'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js'
import Select, { MultiValue, SingleValue } from 'react-select'
import { fetchRoutineEntries } from '../services/api'
import { processActivityData } from '../utils/dataProcessor'
import { ActivitySummary } from '../types'
import './Dashboard.css'

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  ArcElement,
  Title,
  Tooltip,
  Legend,
)

interface FilterOption {
  value: string
  label: string
}

interface RefreshOption {
  value: number // in seconds
  label: string
}

const refreshOptions: RefreshOption[] = [
  { value: 2, label: '2 seconds' },
  { value: 10, label: '10 seconds' },
  { value: 30, label: '30 seconds' },
  { value: 60, label: '1 minute' },
  { value: 300, label: '5 minutes' },
  { value: 0, label: 'Disabled' },
]

const Dashboard: React.FC = () => {
  const [activitySummary, setActivitySummary] = useState<ActivitySummary[]>([])
  const [totalDuration, setTotalDuration] = useState(0)
  const [selectedActivities, setSelectedActivities] = useState<
    MultiValue<FilterOption>
  >([])
  const [availableActivities, setAvailableActivities] = useState<
    FilterOption[]
  >([])
  const [refreshInterval, setRefreshInterval] = useState<RefreshOption>(
    refreshOptions[1],
  ) // Default: 30 seconds

  // Load data from backend
  const loadData = useCallback(async () => {
    const entries = await fetchRoutineEntries()
    const { activitySummary, totalDuration } = processActivityData(entries)

    // Update available activities for the filter
    const activityOptions = activitySummary.map((summary) => ({
      value: summary.activity,
      label: summary.activity,
    }))

    setAvailableActivities(activityOptions)

    // Load selected activities from localStorage or default to all
    const savedActivities = localStorage.getItem('selectedActivities')
    if (savedActivities) {
      const parsedActivities: FilterOption[] = JSON.parse(savedActivities)
      const validActivities = parsedActivities.filter((option) =>
        activityOptions.some((a) => a.value === option.value),
      )
      setSelectedActivities(
        validActivities.length > 0 ? validActivities : activityOptions,
      )
    } else {
      setSelectedActivities(activityOptions)
    }

    setActivitySummary(activitySummary)
    setTotalDuration(totalDuration)
  }, [])

  // Initial data load and localStorage setup
  useEffect(() => {
    // Load refresh interval from localStorage
    const savedInterval = localStorage.getItem('refreshInterval')
    if (savedInterval) {
      const interval =
        refreshOptions.find((opt) => opt.value === Number(savedInterval)) ||
        refreshOptions[1]
      setRefreshInterval(interval)
    }

    loadData()
  }, [loadData])

  // Set up auto-refresh
  useEffect(() => {
    if (refreshInterval.value === 0) return // Disabled

    const intervalId = setInterval(() => {
      loadData()
    }, refreshInterval.value * 1000)

    return () => clearInterval(intervalId) // Cleanup on unmount or interval change
  }, [refreshInterval, loadData])

  // Filter activity summary based on selected activities
  const filteredSummary = activitySummary.filter((summary) =>
    selectedActivities.some((selected) => selected.value === summary.activity),
  )

  // Calculate total duration for filtered activities
  const filteredTotalDuration = filteredSummary.reduce(
    (sum, summary) => sum + summary.totalDuration,
    0,
  )

  const activityPieData = {
    labels: filteredSummary.map((summary) => summary.activity),
    datasets: [
      {
        data: filteredSummary.map((summary) => summary.totalDuration / 60),
        backgroundColor: [
          '#FF6384',
          '#36A2EB',
          '#FFCE56',
          '#4BC0C0',
          '#9966FF',
          '#FF9F40',
          '#FF6384',
          '#36A2EB',
          '#FFCE56',
        ],
      },
    ],
  }

  const specificActivityBarData = {
    labels: filteredSummary.flatMap((summary) =>
      summary.specificActivities.map((sa) => `${summary.activity}: ${sa.name}`),
    ),
    datasets: [
      {
        label: 'Duration (minutes)',
        data: filteredSummary.flatMap((summary) =>
          summary.specificActivities.map((sa) => sa.duration / 60),
        ),
        backgroundColor: '#36A2EB',
      },
    ],
  }

  const formatDuration = (seconds: number): string => {
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    return `${hours}h ${minutes}m`
  }

  const handleFilterChange = (selected: MultiValue<FilterOption>) => {
    setSelectedActivities(selected)
    localStorage.setItem('selectedActivities', JSON.stringify(selected))
  }

  const handleRefreshChange = (selected: SingleValue<RefreshOption>) => {
    if (selected) {
      setRefreshInterval(selected)
      localStorage.setItem('refreshInterval', selected.value.toString())
    }
  }

  return (
    <div className="dashboard">
      <h1>Daily Activity Dashboard</h1>
      <h3>Total Time Tracked: {formatDuration(filteredTotalDuration)}</h3>

      <div className="filter-container">
        <div className="filter-item">
          <label htmlFor="activity-filter">Filter Activities:</label>
          <Select
            id="activity-filter"
            isMulti
            options={availableActivities}
            value={selectedActivities}
            onChange={handleFilterChange}
            placeholder="Select activities..."
            className="activity-select"
            classNamePrefix="select"
          />
        </div>
        <div className="filter-item">
          <label htmlFor="refresh-interval">Refresh Interval:</label>
          <Select
            id="refresh-interval"
            options={refreshOptions}
            value={refreshInterval}
            onChange={handleRefreshChange}
            placeholder="Select refresh interval..."
            className="refresh-select"
            classNamePrefix="select"
          />
        </div>
      </div>

      <div className="charts-container">
        <div className="chart">
          <h2>Activity Distribution</h2>
          {filteredSummary.length > 0 ? (
            <Pie
              data={activityPieData}
              options={{
                plugins: {
                  legend: { position: 'right' },
                  tooltip: {
                    callbacks: {
                      label: (context) =>
                        `${context.label}: ${formatDuration(
                          (context.raw as number) * 60,
                        )}`,
                    },
                  },
                },
              }}
            />
          ) : (
            <p>No activities selected</p>
          )}
        </div>

        <div className="chart">
          <h2>Specific Activities</h2>
          {filteredSummary.length > 0 ? (
            <Bar
              data={specificActivityBarData}
              options={{
                plugins: {
                  legend: { display: false },
                  tooltip: {
                    callbacks: {
                      label: (context) =>
                        `${context.label}: ${formatDuration(
                          (context.raw as number) * 60,
                        )}`,
                    },
                  },
                },
                scales: {
                  y: {
                    title: { display: true, text: 'Duration (minutes)' },
                  },
                },
              }}
            />
          ) : (
            <p>No activities selected</p>
          )}
        </div>
      </div>

      <div className="activity-list">
        <h2>Activity Details</h2>
        {filteredSummary.length > 0 ? (
          filteredSummary.map((summary) => (
            <div key={summary.activity} className="activity-item">
              <h3>
                {summary.activity} ({formatDuration(summary.totalDuration)})
              </h3>
              <ul>
                {summary.specificActivities.map((sa) => (
                  <li key={sa.name}>
                    {sa.name}: {formatDuration(sa.duration)}
                  </li>
                ))}
              </ul>
            </div>
          ))
        ) : (
          <p>No activities selected</p>
        )}
      </div>
    </div>
  )
}

export default Dashboard

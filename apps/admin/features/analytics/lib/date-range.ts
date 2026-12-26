import * as React from "react"

export const RANGE_OPTIONS = [7, 30, 90] as const
export type RangeDays = (typeof RANGE_OPTIONS)[number]

export function isoDaysAgo(days: number) {
  const d = new Date()
  d.setUTCDate(d.getUTCDate() - (days - 1))
  return d.toISOString().slice(0, 10)
}

export function useDateRange(defaultDays: RangeDays = 30) {
  const [rangeDays, setRangeDays] = React.useState<RangeDays>(defaultDays)
  const to = React.useMemo(() => new Date().toISOString().slice(0, 10), [])
  const from = React.useMemo(() => isoDaysAgo(rangeDays), [rangeDays])

  return { rangeDays, setRangeDays, from, to }
}

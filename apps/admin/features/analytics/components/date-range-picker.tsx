"use client"

import { FilterPills } from "@/components/filter-pills"
import {
  RANGE_OPTIONS,
  type RangeDays,
} from "@/features/analytics/lib/date-range"

const OPTIONS = RANGE_OPTIONS.map((d) => ({
  label: `${d}d`,
  value: String(d),
}))

export function DateRangePicker({
  value,
  onChange,
}: {
  value: RangeDays
  onChange: (days: RangeDays) => void
}) {
  return (
    <FilterPills
      options={OPTIONS}
      value={String(value)}
      onChange={(next) => onChange(Number(next) as RangeDays)}
    />
  )
}

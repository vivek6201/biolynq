"use client"

import * as React from "react"
import { Popover as PopoverPrimitive } from "@base-ui/react/popover"
import { cn } from "cn"
import { CalendarIcon, ChevronLeftIcon, ChevronRightIcon, ClockIcon } from "lucide-react"

import { Button } from "@workspace/ui/components/button"

const WEEKDAYS = ["Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"]

function parseDateValue(value?: string): { date: Date | null; datePart: string; timePart: string } {
  if (!value) return { date: null, datePart: "", timePart: "23:59" }
  const [datePart = "", rawTime = "23:59"] = value.split("T")
  const [y, m, d] = datePart.split("-").map(Number)
  if (!y || !m || !d) return { date: null, datePart: "", timePart: "23:59" }
  const timePart = rawTime.slice(0, 5) || "23:59"
  const [hh, mm] = timePart.split(":").map(Number)
  const dt = new Date(y, m - 1, d, Number.isFinite(hh) ? hh : 0, Number.isFinite(mm) ? mm : 0)
  return Number.isNaN(dt.getTime())
    ? { date: null, datePart: "", timePart: "23:59" }
    : { date: dt, datePart, timePart }
}

function formatISODate(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, "0")
  const day = String(d.getDate()).padStart(2, "0")
  return `${y}-${m}-${day}`
}

function formatDisplayDate(d: Date, showTime: boolean): string {
  const dateLabel = d.toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
  })
  if (!showTime) return dateLabel
  const hh = String(d.getHours()).padStart(2, "0")
  const mm = String(d.getMinutes()).padStart(2, "0")
  return `${dateLabel} · ${hh}:${mm}`
}

export function DatePicker({
  value,
  onChange,
  placeholder = "Pick a date",
  disabled = false,
  showTime = false,
  className,
}: {
  value: string // YYYY-MM-DD (or YYYY-MM-DDTHH:mm when showTime is true)
  onChange: (next: string) => void
  placeholder?: string
  disabled?: boolean
  showTime?: boolean
  className?: string
}) {
  const parsed = React.useMemo(() => parseDateValue(value), [value])
  const selected = parsed.date
  const [open, setOpen] = React.useState(false)
  const [viewDate, setViewDate] = React.useState<Date>(() => {
    const base = selected ?? new Date()
    return new Date(base.getFullYear(), base.getMonth(), 1)
  })

  React.useEffect(() => {
    if (open) {
      const base = selected ?? new Date()
      setViewDate(new Date(base.getFullYear(), base.getMonth(), 1))
    }
  }, [open, selected])

  const year = viewDate.getFullYear()
  const month = viewDate.getMonth()
  const firstDayOffset = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const todayISO = formatISODate(new Date())

  const cells: (number | null)[] = []
  for (let i = 0; i < firstDayOffset; i++) cells.push(null)
  for (let d = 1; d <= daysInMonth; d++) cells.push(d)

  const monthLabel = viewDate.toLocaleDateString(undefined, {
    month: "long",
    year: "numeric",
  })

  return (
    <PopoverPrimitive.Root open={open} onOpenChange={setOpen}>
      <PopoverPrimitive.Trigger
        disabled={disabled}
        data-slot="date-picker-trigger"
        className={cn(
          "flex h-9 w-full items-center justify-between gap-2 rounded-lg border border-input bg-transparent px-2.5 text-left text-xs font-normal whitespace-nowrap transition-colors outline-none select-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-input/30 dark:hover:bg-input/50",
          !selected && "text-muted-foreground",
          className,
        )}
      >
        <span className="truncate">
          {selected ? formatDisplayDate(selected, showTime) : placeholder}
        </span>
        <CalendarIcon className="size-3.5 shrink-0 text-muted-foreground" />
      </PopoverPrimitive.Trigger>

      <PopoverPrimitive.Portal>
        <PopoverPrimitive.Positioner
          side="bottom"
          sideOffset={6}
          align="start"
          className="isolate z-50"
        >
          <PopoverPrimitive.Popup
            data-slot="date-picker-content"
            className="w-64 rounded-xl border border-border bg-popover p-3 text-popover-foreground shadow-lg ring-1 ring-foreground/5 outline-none data-open:animate-in data-open:fade-in-0 data-open:zoom-in-95 data-closed:animate-out data-closed:fade-out-0 data-closed:zoom-out-95"
          >
            <div className="mb-2.5 flex items-center justify-between">
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                onClick={() => setViewDate(new Date(year, month - 1, 1))}
                aria-label="Previous month"
              >
                <ChevronLeftIcon className="size-4" />
              </Button>
              <span className="text-xs font-semibold">{monthLabel}</span>
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                onClick={() => setViewDate(new Date(year, month + 1, 1))}
                aria-label="Next month"
              >
                <ChevronRightIcon className="size-4" />
              </Button>
            </div>

            <div className="mb-1 grid grid-cols-7 gap-1 text-center">
              {WEEKDAYS.map((day) => (
                <span
                  key={day}
                  className="text-[10px] font-medium text-muted-foreground"
                >
                  {day}
                </span>
              ))}
            </div>

            <div className="grid grid-cols-7 gap-1">
              {cells.map((day, idx) => {
                if (day === null) return <span key={`empty-${idx}`} />
                const cellDate = new Date(year, month, day)
                const iso = formatISODate(cellDate)
                const isSelected = parsed.datePart === iso
                const isToday = iso === todayISO

                return (
                  <button
                    key={iso}
                    type="button"
                    onClick={() => {
                      if (showTime) {
                        onChange(`${iso}T${parsed.timePart}`)
                      } else {
                        onChange(iso)
                        setOpen(false)
                      }
                    }}
                    className={cn(
                      "flex h-8 w-8 items-center justify-center rounded-lg text-xs transition-colors outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-2 focus-visible:ring-ring",
                      isSelected &&
                        "bg-primary font-semibold text-primary-foreground hover:bg-primary hover:text-primary-foreground",
                      !isSelected &&
                        isToday &&
                        "border border-primary/40 font-medium text-foreground",
                    )}
                  >
                    {day}
                  </button>
                )
              })}
            </div>

            {showTime ? (
              <div className="mt-3 flex items-center justify-between gap-2 border-t border-border/70 pt-2.5">
                <label className="flex items-center gap-1.5 text-[11px] font-medium text-muted-foreground">
                  <ClockIcon className="size-3.5" />
                  <input
                    type="time"
                    value={parsed.timePart}
                    onChange={(e) => {
                      const nextTime = e.target.value || "23:59"
                      const baseDate = parsed.datePart || todayISO
                      onChange(`${baseDate}T${nextTime}`)
                    }}
                    className="h-7 rounded-md border border-input bg-background px-1.5 text-xs text-foreground outline-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/40"
                  />
                </label>
                <div className="flex items-center gap-1">
                  {value ? (
                    <Button
                      type="button"
                      variant="ghost"
                      size="sm"
                      className="h-7 px-2 text-[11px]"
                      onClick={() => {
                        onChange("")
                        setOpen(false)
                      }}
                    >
                      Clear
                    </Button>
                  ) : null}
                  <Button
                    type="button"
                    size="sm"
                    className="h-7 px-2.5 text-[11px]"
                    onClick={() => setOpen(false)}
                  >
                    Done
                  </Button>
                </div>
              </div>
            ) : null}
          </PopoverPrimitive.Popup>
        </PopoverPrimitive.Positioner>
      </PopoverPrimitive.Portal>
    </PopoverPrimitive.Root>
  )
}

"use client"

import type { BreakdownItem } from "@workspace/api-client"
import { motion } from "motion/react"
import { SpotlightCard } from "@/components/motion/primitives"

export function BreakdownCard({
  title,
  items,
}: {
  title: string
  items?: BreakdownItem[] | null
}) {
  const safeItems = items ?? []
  const max = Math.max(1, ...safeItems.map((i) => i.count))
  return (
    <SpotlightCard className="p-5">
      <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
        {title}
      </h3>
      {safeItems.length === 0 ? (
        <p className="mt-4 text-xs text-muted-foreground">No data yet.</p>
      ) : (
        <div className="mt-4 space-y-3">
          {safeItems.map((item) => (
            <div key={item.value} className="space-y-1">
              <div className="flex items-center justify-between text-xs">
                <span className="truncate font-medium">{item.value}</span>
                <span className="ml-2 tabular-nums text-muted-foreground">
                  {item.count.toLocaleString()}
                </span>
              </div>
              <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                <motion.div
                  initial={{ width: 0 }}
                  animate={{ width: `${(item.count / max) * 100}%` }}
                  transition={{ duration: 0.45, ease: "easeOut" }}
                  className="h-full rounded-full bg-linear-to-r from-indigo-500 to-violet-500"
                />
              </div>
            </div>
          ))}
        </div>
      )}
    </SpotlightCard>
  )
}

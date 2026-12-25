"use client"

import type { LucideIcon } from "lucide-react"
import { AnimatedNumber, SpotlightCard } from "@/components/motion/primitives"
import { Skeleton } from "@/components/ui/primitives"
import { cn } from "@workspace/ui/lib/utils"

export function KpiCard({
  label,
  value,
  icon: Icon,
  loading = false,
  accentClass = "text-indigo-500",
}: {
  label: string
  value: number
  icon: LucideIcon
  loading?: boolean
  accentClass?: string
}) {
  return (
    <SpotlightCard className="p-5">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium text-muted-foreground">
          {label}
        </span>
        <Icon className={cn("h-4 w-4", accentClass)} />
      </div>
      <div className="mt-3 text-3xl font-semibold tracking-tight tabular-nums">
        {loading ? (
          <Skeleton className="h-9 w-20" />
        ) : (
          <AnimatedNumber value={value} />
        )}
      </div>
    </SpotlightCard>
  )
}

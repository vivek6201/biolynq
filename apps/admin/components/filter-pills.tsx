"use client"

import { Tabs, TabsList, TabsTrigger } from "@workspace/ui/components/tabs"

export interface FilterOption<T extends string> {
  label: string
  value: T
}

export function FilterPills<T extends string>({
  options,
  value,
  onChange,
}: {
  options: readonly FilterOption<T>[]
  value: T
  onChange: (value: T) => void
}) {
  return (
    <Tabs
      value={value}
      onValueChange={(next) => {
        if (typeof next === "string") onChange(next as T)
      }}
    >
      <TabsList className="rounded-xl bg-card p-1">
        {options.map((opt) => (
          <TabsTrigger
            key={opt.value}
            value={opt.value}
            className="rounded-lg px-3 py-1 text-xs data-active:border-transparent data-active:bg-foreground data-active:text-background"
          >
            {opt.label}
          </TabsTrigger>
        ))}
      </TabsList>
    </Tabs>
  )
}
